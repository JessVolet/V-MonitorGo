package api

import (
	"net/http"
	"time"
	"v-monitor/internal/collector"
)

func NewRouter(cache *collector.Cache) http.Handler {
	h := NewHandler(cache)
	mux := http.NewServeMux()

	mux.HandleFunc("/", h.All)
	mux.HandleFunc("/api/all", h.All)
	mux.HandleFunc("/api/static", h.Static)
	mux.HandleFunc("/api/overview", h.Overview)
	mux.HandleFunc("/api/dynamic", h.Overview)
	mux.HandleFunc("/api/storage", h.Storage)
	mux.HandleFunc("/api/network", h.Network)
	mux.HandleFunc("/api/containers", h.Containers)
	mux.HandleFunc("/api/alerts", h.Alerts)
	mux.HandleFunc("/api/health", h.Health)
	mux.HandleFunc("/health", h.Health)

	return mux
}

func NewServer(addr string, cache *collector.Cache) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      NewRouter(cache),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
}
