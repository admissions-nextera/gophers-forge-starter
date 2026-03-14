package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Handler struct {
	store *Store
}

func NewHandler(s *Store) *Handler {
	return &Handler{store: s}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.URL == "" || !strings.HasPrefix(req.URL, "http") {
		writeError(w, http.StatusBadRequest, "url is required and must start with http")
		return
	}
	baseURL := "http://" + r.Host
	link := h.store.Save(req.URL, baseURL)
	writeJSON(w, http.StatusCreated, link)
}

func (h *Handler) ListLinks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.List())
}

func (h *Handler) GetLink(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	link, err := h.store.Get(code)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}
	writeJSON(w, http.StatusOK, link)
}

func (h *Handler) DeleteLink(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	err := h.store.Delete(code)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	link, err := h.store.Get(code)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "short link not found")
		return
	}
	h.store.IncrClick(code)
	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
