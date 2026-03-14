package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// ─────────────────────────────────────────
// STEP 1 — Handler struct
// Holds a pointer to the Store.
// This is dependency injection — the store
// is created once in main() and shared here.
// ─────────────────────────────────────────
type Handler struct {
	// TODO: store *Store
}

// ─────────────────────────────────────────
// STEP 2 — NewHandler(s *Store) *Handler
// Constructor. Returns &Handler{store: s}.
// ─────────────────────────────────────────
func NewHandler(s *Store) *Handler {
	// TODO
	return nil
}

// ─────────────────────────────────────────
// STEP 3 — writeJSON helper
// Sets Content-Type: application/json,
// calls w.WriteHeader(status),
// and encodes v with json.NewEncoder(w).
// If v is nil, skip the Encode call.
// ─────────────────────────────────────────
func writeJSON(w http.ResponseWriter, status int, v any) {
	// TODO
}

// ─────────────────────────────────────────
// STEP 4 — writeError helper
// Calls writeJSON with a map{"error": msg}.
// ─────────────────────────────────────────
func writeError(w http.ResponseWriter, status int, msg string) {
	// TODO
}

// ─────────────────────────────────────────
// STEP 5 — Shorten (POST /api/shorten)
// 1. Decode JSON body into struct{ URL string `json:"url"` }
// 2. Validate: URL must not be empty and must start with "http"
//    → 400 Bad Request if invalid
// 3. Build baseURL from r.Host
// 4. Call h.store.Save(req.URL, baseURL)
// 5. Respond 201 Created with the Link
// ─────────────────────────────────────────
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	// TODO
	_ = strings.HasPrefix // hint: use this to validate the URL
}

// ─────────────────────────────────────────
// STEP 6 — ListLinks (GET /api/links)
// Respond 200 OK with h.store.List()
// ─────────────────────────────────────────
func (h *Handler) ListLinks(w http.ResponseWriter, r *http.Request) {
	// TODO
}

// ─────────────────────────────────────────
// STEP 7 — GetLink (GET /api/links/{code})
// 1. Get code from r.PathValue("code")
// 2. Call h.store.Get(code)
// 3. If errors.Is(err, ErrNotFound) → 404
// 4. Otherwise respond 200 with the link
// ─────────────────────────────────────────
func (h *Handler) GetLink(w http.ResponseWriter, r *http.Request) {
	// TODO
	_ = errors.Is // hint
}

// ─────────────────────────────────────────
// STEP 8 — DeleteLink (DELETE /api/links/{code})
// 1. Get code from r.PathValue("code")
// 2. Call h.store.Delete(code)
// 3. If ErrNotFound → 404
// 4. Otherwise respond 204 No Content (nil body)
// ─────────────────────────────────────────
func (h *Handler) DeleteLink(w http.ResponseWriter, r *http.Request) {
	// TODO
}

// ─────────────────────────────────────────
// STEP 9 — Redirect (GET /r/{code})
// 1. Get code from r.PathValue("code")
// 2. Call h.store.Get(code) — 404 if not found
// 3. Call h.store.IncrClick(code)
// 4. http.Redirect(w, r, link.OriginalURL, http.StatusFound)
// ─────────────────────────────────────────
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	// TODO
}

// ─────────────────────────────────────────
// healthHandler — already implemented!
// GET /health → 200 {"status":"ok"}
// ─────────────────────────────────────────
func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Keep compiler happy
var _ = json.NewDecoder
