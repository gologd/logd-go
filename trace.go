package logd

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// TraceMiddleware attaches a request-specific ID to the current request
// context. That way, every downstream slog.*Context call automatically
// includes a trace_id that correlates all log events within a given HTTP
// request.
func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use the ID from the request header, if provided.
		traceID := r.Header.Get("X-Request-ID")

		// Otherwise, generate a new request-specific ID.
		if traceID == "" {
			var b [8]byte
			_, _ = rand.Read(b[:])
			traceID = "tr-" + hex.EncodeToString(b[:])
		}

		// Attach the ID to the request context.
		ctx := WithTraceID(r.Context(), traceID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
