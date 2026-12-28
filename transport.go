package logd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const ctxOperation ctxKey = "logd_operation"

// WithOperation tags outbound HTTP calls in ctx with a logical operation name.
func WithOperation(ctx context.Context, operation string) context.Context {
	return context.WithValue(ctx, ctxOperation, operation)
}

// LoggingTransport wraps an http.RoundTripper to automatically log request JSON,
// response JSON, HTTP status, latency, and network errors for an external API.
type LoggingTransport struct {
	Provider     string
	Base         http.RoundTripper
	MaxBodyBytes int64
}

func (t *LoggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	limit := t.MaxBodyBytes
	if limit <= 0 {
		limit = 128 * 1024
	}

	var reqBody []byte
	if req.Body != nil {
		reqBody, _ = io.ReadAll(io.LimitReader(req.Body, limit))
		req.Body.Close()
		req.Body = io.NopCloser(bytes.NewReader(reqBody))
	}

	logger := slog.Default().With(
		"provider", t.Provider,
		"method", req.Method,
		"url", req.URL.String(),
	)
	if traceID, _ := req.Context().Value(ctxTraceID).(string); traceID != "" {
		logger = logger.With("trace_id", traceID)
	}
	if op, _ := req.Context().Value(ctxOperation).(string); op != "" {
		logger = logger.With("operation", op)
	}
	if len(reqBody) > 0 {
		logger = logger.With("request", toJSONOrString(reqBody))
	}

	start := time.Now()
	resp, err := base.RoundTrip(req)
	durationMs := time.Since(start).Milliseconds()

	if err != nil {
		logger.ErrorContext(req.Context(), "Outbound API network error",
			"duration_ms", durationMs,
			"error", err.Error(),
		)
		return nil, err
	}

	var respBody []byte
	if resp.Body != nil {
		respBody, _ = io.ReadAll(io.LimitReader(resp.Body, limit))
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(respBody))
	}

	logger = logger.With(
		"http_status", resp.StatusCode,
		"duration_ms", durationMs,
	)
	if len(respBody) > 0 {
		logger = logger.With("response", toJSONOrString(respBody))
	}

	if resp.StatusCode >= 400 {
		logger.ErrorContext(req.Context(), "Outbound API returned error response")
	} else {
		logger.InfoContext(req.Context(), "Outbound API request completed")
	}

	return resp, nil
}

func toJSONOrString(raw []byte) any {
	if json.Valid(raw) {
		return json.RawMessage(raw)
	}
	return string(raw)
}
