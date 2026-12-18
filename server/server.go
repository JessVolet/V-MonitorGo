package server

import (
	"encoding/json"
	"net/http"
	"time"
	"v-monitor/core"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func NewHandler(m *core.Monitor) http.Handler {
	mux := http.NewServeMux()

	allHandler := func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, m.Snapshot())
	}

	mux.HandleFunc("/", allHandler)
	mux.HandleFunc("/api/all", allHandler)

	mux.HandleFunc("/api/dynamic", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, m.DynamicSnapshot())
	})

	mux.HandleFunc("/api/static", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, m.StaticSnapshot())
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return mux
}

func NewServer(addr string, m *core.Monitor) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      NewHandler(m),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
}
