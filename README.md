# logd-go

Go [`log/slog`](https://pkg.go.dev/log/slog) handler, HTTP trace middleware, and `http.RoundTripper` logger for shipping structured JSON logs to **Log'd**.

- **No external dependencies:** Uses only the Go standard library (`Go 1.21+`).
- **Drop-in `slog.Handler`:** Add one startup handler. No changes required to existing `slog` calls.
- **Non-blocking batch delivery:** Buffers log entries in memory and flushes batches asynchronously every 1s or 100 events, with graceful `Close()` draining on shutdown.
- **Request correlation (`TraceMiddleware`):** Propagates a shared `trace_id` via `context.Context` across every downstream `slog.*Context` call in an HTTP request.
- **Outbound HTTP telemetry (`LoggingTransport`):** Wraps `http.Client.Transport` to automatically capture request JSON, response JSON, status codes, latencies, and errors.

## Installation

```bash
go get github.com/gologd/logd-go
```

## Quickstart

Within `main.go`:

- Initialize `logd.NewHandler`
- Register it with `slog.SetDefault`
- Call `defer logdHandler.Close()` during shutdown
- Optionally correlate requests witha a shared `trace_id`

```go
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gologd/logd-go"
)

func main() {
	// Initialize Log'd at startup.
	logdHandler := logd.NewHandler(
		os.Getenv("LOGD_INGEST_URL"),  // https://api.gologd.com/ingest
		os.Getenv("LOGD_INGEST_KEY"),  // Your Log'd API ingest key
		os.Getenv("APPLICATION_NAME"), // e.g. billing-api
		os.Getenv("ENVIRONMENT_NAME"), // e.g. production
		slog.LevelDebug,
	)
	// Flush logs at shutdown.
	defer logdHandler.Close()

	// Log shipping option A:
	// Ship exclusively to Log'd.
	slog.SetDefault(slog.New(logdHandler))

	// Log shipping option B:
	// Ship to both stdout and Log'd. (NewMultiHandler requires Go 1.26+.)
	// stdoutHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	// slog.SetDefault(slog.New(slog.NewMultiHandler(stdoutHandler, logdHandler)))

	// Wire your existing services and routes as usual.
	mux := http.NewServeMux()
	// [...]

	// Optional: Automatically attach a shared trace_id to every log event in a reqeust.
	_ = http.ListenAndServe(":8080", logd.TraceMiddleware(mux))
}
```

## Outbound HTTP Request and Response Logging

Wrap `http.Client.Transport` in `logd.LoggingTransport` to automatically capture JSON request bodies, JSON response bodies, HTTP status codes, latencies, and network errors without repeating parameters across API methods:

```go
client := &http.Client{
	Timeout:   10 * time.Second,
	Transport: &logd.LoggingTransport{Provider: "stripe"},
}

ctx = logd.WithOperation(ctx, "create_payment_intent")
resp, err := client.Do(req.WithContext(ctx))
```

## Documentation and Reference

- **Full Go Integration Guide:** [https://docs.gologd.com/ingestion/go](https://docs.gologd.com/ingestion/go)
- **API Reference:** [https://pkg.go.dev/github.com/gologd/logd-go](https://pkg.go.dev/github.com/gologd/logd-go)

## License

MIT
