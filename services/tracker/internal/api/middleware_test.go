package api

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// serve runs one request through both kinds of middleware around the handler,
// and returns the response and what was logged.
func serve(path string, handler http.HandlerFunc) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	rec := httptest.NewRecorder()
	logRequests(logger, recoverPanics(logger, handler)).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec, logs.String()
}

func TestRequestsAreLogged(t *testing.T) {
	_, logs := serve("/api/games", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	for _, want := range []string{"method=GET", "path=/api/games", "status=418", "duration="} {
		if !strings.Contains(logs, want) {
			t.Errorf("log %q is missing %q", logs, want)
		}
	}
}

func TestStatusIsLoggedWhenOnlyABodyIsWritten(t *testing.T) {
	_, logs := serve("/api/games", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hello"))
	})

	if !strings.Contains(logs, "status=200") {
		t.Errorf("log = %q", logs)
	}
}

func TestHealthyHealthChecksAreNotLogged(t *testing.T) {
	_, logs := serve("/health", health)

	if logs != "" {
		t.Errorf("log = %q, want nothing", logs)
	}
}

func TestPanicBecomesAServerError(t *testing.T) {
	rec, logs := serve("/api/games", func(http.ResponseWriter, *http.Request) {
		panic("private detail")
	})

	want := `{"error":{"code":"internal","message":"something went wrong"}}`
	if rec.Code != http.StatusInternalServerError || strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
	for _, want := range []string{"private detail", "middleware_test.go", "status=500"} {
		if !strings.Contains(logs, want) {
			t.Errorf("log is missing %q: %s", want, logs)
		}
	}
}

func TestPanicAfterWritingDropsTheConnection(t *testing.T) {
	defer func() {
		if cause := recover(); cause != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", cause)
		}
	}()

	serve("/api/games", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("half a resp"))
		panic("broke")
	})
	t.Error("the panic did not continue")
}
