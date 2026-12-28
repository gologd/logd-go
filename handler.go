package logd

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type ctxKey string

const ctxTraceID ctxKey = "logd_trace_id"

// WithTraceID attaches a trace ID to the context so that all downstream slog
// calls include it automatically.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, ctxTraceID, traceID)
}

type sink struct {
	endpoint string
	apiKey   string
	client   *http.Client
	mu       sync.Mutex
	buffer   []map[string]any
	flushCh  chan struct{}
	done     chan struct{}
	wg       sync.WaitGroup
}

// Handler buffers slog records in memory and flushes batches to Log'd.
type Handler struct {
	sink     *sink
	service  string
	env      string
	minLevel slog.Level
	attrs    []slog.Attr
	group    string
}

// NewHandler constructs a Log'd slog.Handler and starts its background batch
// flusher.
func NewHandler(endpoint, apiKey, service, env string, minLevel slog.Level) *Handler {
	s := &sink{
		endpoint: endpoint,
		apiKey:   apiKey,
		client:   &http.Client{Timeout: 5 * time.Second},
		flushCh:  make(chan struct{}, 1),
		done:     make(chan struct{}),
	}
	s.wg.Add(1)
	go s.loop()
	return &Handler{sink: s, service: service, env: env, minLevel: minLevel}
}

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.minLevel
}

func (h *Handler) Handle(ctx context.Context, r slog.Record) error {
	entry := map[string]any{
		"timestamp":   r.Time.UTC().Format(time.RFC3339Nano),
		"level":       r.Level.String(),
		"service":     h.service,
		"environment": h.env,
		"message":     r.Message,
	}
	if traceID, _ := ctx.Value(ctxTraceID).(string); traceID != "" {
		entry["trace_id"] = traceID
	}

	for _, a := range h.attrs {
		entry[a.Key] = a.Value.Resolve().Any()
	}
	r.Attrs(func(a slog.Attr) bool {
		key := a.Key
		if h.group != "" {
			key = h.group + "." + key
		}
		entry[key] = a.Value.Resolve().Any()
		return true
	})

	h.sink.enqueue(entry)
	return nil
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &clone
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	if clone.group == "" {
		clone.group = name
	} else {
		clone.group = clone.group + "." + name
	}
	return &clone
}

// Close stops the background flusher and sends any remaining buffered logs.
func (h *Handler) Close() {
	close(h.sink.done)
	h.sink.wg.Wait()
}

func (s *sink) enqueue(entry map[string]any) {
	s.mu.Lock()
	if len(s.buffer) >= 2000 {
		copy(s.buffer, s.buffer[1:])
		s.buffer[len(s.buffer)-1] = entry
	} else {
		s.buffer = append(s.buffer, entry)
	}
	shouldSignal := len(s.buffer) >= 100
	s.mu.Unlock()

	if shouldSignal {
		select {
		case s.flushCh <- struct{}{}:
		default:
		}
	}
}

func (s *sink) loop() {
	defer s.wg.Done()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.flush()
		case <-s.flushCh:
			s.flush()
		case <-s.done:
			s.flush()
			return
		}
	}
}

func (s *sink) flush() {
	s.mu.Lock()
	if len(s.buffer) == 0 {
		s.mu.Unlock()
		return
	}
	batch := s.buffer
	s.buffer = nil
	s.mu.Unlock()

	body, err := json.Marshal(batch)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}
