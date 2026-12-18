package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"v-monitor/internal/collector"
)

type Handler struct {
	cache *collector.Cache
}

func NewHandler(cache *collector.Cache) *Handler {
	return &Handler{cache: cache}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("[ERROR] json encode failed: %v", err)
	}
}

func (h *Handler) Static(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.Static())
}

func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.Overview())
}

func (h *Handler) Storage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.Storage())
}

func (h *Handler) Network(w http.ResponseWriter, r *http.Request) {
	includeAll := r.URL.Query().Get("all") == "true"
	writeJSON(w, http.StatusOK, h.cache.Network(includeAll))
}

func (h *Handler) Containers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.Containers())
}

func (h *Handler) ContainerByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/containers/")
	if id == "" {
		h.Containers(w, r)
		return
	}

	includeSize := r.URL.Query().Get("size") == "true"
	item, ok := h.cache.Container(id, includeSize)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "container not found"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func parseLimit(raw string, defaultVal int) int {
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultVal
	}
	if v > 50 {
		return 50
	}
	return v
}

func (h *Handler) StorageTop(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	limit := parseLimit(r.URL.Query().Get("limit"), 10)
	data, err := h.cache.StorageTop(path, limit)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (h *Handler) Processes(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r.URL.Query().Get("limit"), 10)
	writeJSON(w, http.StatusOK, h.cache.Processes(limit))
}

func (h *Handler) Alerts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.Alerts())
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.Health())
}

func (h *Handler) All(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.cache.All())
}
