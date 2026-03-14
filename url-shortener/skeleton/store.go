package main

import (
	"errors"
	"math/rand"
	"sync"
	"time"
)

// ─────────────────────────────────────────
// STEP 1 — Sentinel error
// Define an exported error variable called
// ErrNotFound using errors.New().
// Handlers will use errors.Is(err, ErrNotFound)
// to decide which HTTP status to return.
// ─────────────────────────────────────────
var ErrNotFound = errors.New("") // TODO: fill in the message

// ─────────────────────────────────────────
// STEP 2 — Link struct
// Fields (all exported, all JSON-tagged):
//   Code        string    `json:"code"`
//   OriginalURL string    `json:"original_url"`
//   ShortURL    string    `json:"short_url"`
//   Clicks      int       `json:"clicks"`
//   CreatedAt   time.Time `json:"created_at"`
// ─────────────────────────────────────────
type Link struct {
	// TODO: add fields with json tags
}

// ─────────────────────────────────────────
// STEP 3 — Store struct
// Has two unexported fields:
//   mu    sync.RWMutex
//   links map[string]Link
// ─────────────────────────────────────────
type Store struct {
	// TODO
}

// ─────────────────────────────────────────
// STEP 4 — NewStore() *Store
// Constructor: return a &Store with an
// initialized links map.
// ─────────────────────────────────────────
func NewStore() *Store {
	// TODO
	return nil
}

// ─────────────────────────────────────────
// STEP 5 — Save(originalURL, baseURL string) Link
// - Generate a 6-char code with generateCode(6)
// - Build the ShortURL: baseURL + "/r/" + code
// - Create a Link with all fields set
// - Lock → store → Unlock
// - Return the Link
// ─────────────────────────────────────────
func (s *Store) Save(originalURL, baseURL string) Link {
	// TODO
	return Link{}
}

// ─────────────────────────────────────────
// STEP 6 — Get(code string) (Link, error)
// - RLock → read → RUnlock
// - Return ErrNotFound if code doesn't exist
// ─────────────────────────────────────────
func (s *Store) Get(code string) (Link, error) {
	// TODO
	return Link{}, ErrNotFound
}

// ─────────────────────────────────────────
// STEP 7 — IncrClick(code string)
// - Lock (it's a write — we're modifying Clicks)
// - Read the link, increment Clicks, write back
// - Unlock
// Note: map stores copies — you must read,
// modify, and write back explicitly.
// ─────────────────────────────────────────
func (s *Store) IncrClick(code string) {
	// TODO
}

// ─────────────────────────────────────────
// STEP 8 — List() []Link
// - RLock, iterate map, build slice, RUnlock
// - Return the slice
// ─────────────────────────────────────────
func (s *Store) List() []Link {
	// TODO
	return nil
}

// ─────────────────────────────────────────
// STEP 9 — Delete(code string) error
// - Lock, check existence, delete, Unlock
// - Return ErrNotFound if not found
// ─────────────────────────────────────────
func (s *Store) Delete(code string) error {
	// TODO
	return ErrNotFound
}

// ─────────────────────────────────────────
// generateCode — already implemented for you!
// Returns a random alphanumeric string of length n.
// ─────────────────────────────────────────
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// Keep compiler happy until you fill in the struct
var _ = time.Now
