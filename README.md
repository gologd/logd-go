# logd-go

Go [`log/slog`](https://pkg.go.dev/log/slog) handler, HTTP trace middleware, and `http.RoundTripper` logger for shipping structured JSON logs to **Log'd**.

- **No external dependencies.** Uses only the Go standard library (`Go 1.21+`).
- **Drop-in `slog.Handler`.** No changes required to existing `slog` calls.
- **Non-blocking batch delivery.** Flushes buffered log entries asynchronously every 1s or 100 events, with graceful `Close()` draining on shutdown.
- **Request correlation.** Propagates a shared `trace_id` across every logged entry within an HTTP request.
- **Outbound HTTP telemetry.** Wraps `http.Client.Transport` to automatically capture request JSON, response JSON, status codes, latencies, and errors.

## Installation

```bash
go get github.com/gologd/logd-go
```

## Quickstart

Within `main.go`:

- Initialize `logd.NewHandler`.
- Register it with `slog.SetDefault`.
- Call `logdHandler.Close()` at shutdown.
- Optionally correlate requests witha a shared `trace_id`.

```go
package main

import (
  "log/slog"
  "net/http"
  "os"

  "github.com/gologd/logd-go"
)

func main() {
  // Initialize Log'd handler at startup.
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

- **Go integration with Log'd:** [https://docs.gologd.com/ingestion/go](https://docs.gologd.com/ingestion/go)
- **API Reference:** [https://pkg.go.dev/github.com/gologd/logd-go](https://pkg.go.dev/github.com/gologd/logd-go)

## License

MIT License

Copyright (c) 2026 Log'd

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
