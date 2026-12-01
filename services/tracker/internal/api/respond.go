package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// maxBodyBytes limits request bodies, so a huge upload cannot exhaust memory.
const maxBodyBytes = 1 << 20 // 1 MiB

// errorBody is the one error format of the API (docs/SPEC.md section 5):
//
//	{ "error": { "code": "not_found", "message": "game 42 not found" } }
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status) // headers must be set before this call
	// The status is already sent, so an encoding or network error cannot be reported.
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

func badRequest(w http.ResponseWriter, message string) {
	writeError(w, http.StatusBadRequest, "bad_request", message)
}

func notFound(w http.ResponseWriter, message string) {
	writeError(w, http.StatusNotFound, "not_found", message)
}

// serverError logs the real cause and tells the client nothing about it, since
// internal error messages can reveal details of the system.
func (h *handler) serverError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
}

// decodeJSON reads a request body holding exactly one JSON value into dst. On
// failure it writes the error response itself and returns false.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	// Reject misspelled field names rather than silently ignoring them.
	decoder.DisallowUnknownFields()

	err := decoder.Decode(dst)
	if err == nil {
		// There must be nothing after the first value.
		if _, extra := decoder.Token(); extra != io.EOF {
			err = errors.New("unexpected data after the JSON value")
		}
	}
	if err == nil {
		return true
	}

	var tooLarge *http.MaxBytesError
	var wrongType *json.UnmarshalTypeError
	switch {
	case errors.As(err, &tooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "request_too_large", "request body is too large")
	case errors.Is(err, io.EOF):
		badRequest(w, "request body is empty")
	case errors.As(err, &wrongType) && wrongType.Field != "":
		badRequest(w, fmt.Sprintf("field %q has the wrong type", wrongType.Field))
	case errors.As(err, &wrongType):
		badRequest(w, "a value in the request body has the wrong type")
	default:
		badRequest(w, "invalid JSON: "+strings.TrimPrefix(err.Error(), "json: "))
	}
	return false
}

// pathID reads a positive integer from the URL, such as {id} in /api/games/{id}.
// On failure it writes the error response itself and returns false.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id < 1 {
		badRequest(w, name+" must be a positive whole number")
		return 0, false
	}
	return id, true
}

// jsonRoutingErrors makes the router's own "404 page not found" and "405 method
// not allowed" responses use the API's error format instead of plain text.
func jsonRoutingErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallback, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r) // a route matched; this also fills in PathValue
			return
		}

		// No route matched. Run the router's fallback against a recorder to
		// learn which status it picked, without sending its text to the client.
		recorded := &statusRecorder{header: http.Header{}}
		fallback.ServeHTTP(recorded, r)

		switch recorded.status {
		case http.StatusNotFound:
			notFound(w, "no such endpoint: "+r.URL.Path)
		case http.StatusMethodNotAllowed:
			w.Header().Set("Allow", recorded.header.Get("Allow"))
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed",
				r.Method+" is not allowed on "+r.URL.Path)
		default:
			mux.ServeHTTP(w, r) // for example a redirect to a cleaned-up path
		}
	})
}

// statusRecorder is an http.ResponseWriter that keeps the status and headers and
// throws the body away. Any type with these three methods satisfies the interface.
type statusRecorder struct {
	header http.Header
	status int
}

func (s *statusRecorder) Header() http.Header         { return s.header }
func (s *statusRecorder) WriteHeader(status int)      { s.status = status }
func (s *statusRecorder) Write(b []byte) (int, error) { return len(b), nil }
