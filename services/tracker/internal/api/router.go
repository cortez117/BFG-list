// Package api holds the HTTP layer of tracker-service.
package api

import (
	"encoding/json"
	"net/http"
)

// NewRouter returns the HTTP handler for tracker-service.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	return mux
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "tracker",
	})
}
