package api

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// Middleware is a handler that wraps another one, adding something before or
// after it. These two apply to every request, so no handler has to remember them.

// logRequests writes one log line for each request.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		tracked := &trackingWriter{ResponseWriter: w}

		next.ServeHTTP(tracked, r)

		// Health checks are frequent and only interesting when they fail.
		if r.URL.Path == "/health" && tracked.status == http.StatusOK {
			return
		}
		logger.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", tracked.status, "duration", time.Since(start))
	})
}

// recoverPanics turns a panic in a handler (a bug, such as using a nil pointer)
// into the API's usual 500 response. Without it, net/http survives the panic but
// closes the connection, and the client gets no answer at all.
func recoverPanics(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracked := &trackingWriter{ResponseWriter: w}

		// recover only works inside a deferred function. It returns nil unless a
		// panic is on its way up.
		defer func() {
			cause := recover()
			if cause == nil {
				return
			}
			// This value is how a handler asks net/http to drop the connection.
			if cause == http.ErrAbortHandler {
				panic(cause)
			}
			logger.Error("panic in handler", "method", r.Method, "path", r.URL.Path,
				"panic", cause, "stack", string(debug.Stack()))
			// Part of a response has gone already, so a 500 cannot be sent. Drop
			// the connection, so the client does not take it as complete.
			if tracked.status != 0 {
				panic(http.ErrAbortHandler)
			}
			writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
		}()

		next.ServeHTTP(tracked, r)
	})
}

// trackingWriter notes the status of a response as it is written. Embedding
// http.ResponseWriter gives it all of that type's methods; the two below replace
// the originals and then call them.
type trackingWriter struct {
	http.ResponseWriter
	status int // 0 until something is written
}

func (t *trackingWriter) WriteHeader(status int) {
	t.status = status
	t.ResponseWriter.WriteHeader(status)
}

func (t *trackingWriter) Write(b []byte) (int, error) {
	if t.status == 0 {
		t.status = http.StatusOK // what net/http sends if WriteHeader was skipped
	}
	return t.ResponseWriter.Write(b)
}
