package main

import (
	"fmt"
	"net/http"
	"time"
)

// ─────────────────────────────────────────
// responseWriter wrapper
// The standard http.ResponseWriter doesn't
// let you read the status code after writing it.
// This wrapper intercepts WriteHeader() and
// saves the code so our logger can report it.
//
// It embeds http.ResponseWriter (so it satisfies
// the interface automatically) and adds a status field.
// ─────────────────────────────────────────
type responseWriter struct {
	http.ResponseWriter          // TODO: this is already done — understand why embedding works here
	status              int
}

// WriteHeader intercepts the status code.
// Call the embedded ResponseWriter's WriteHeader too.
func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// ─────────────────────────────────────────
// LoggingMiddleware
// Signature: func(next http.Handler) http.Handler
//
// Inside the returned HandlerFunc:
// 1. Record start time
// 2. Wrap w in &responseWriter{ResponseWriter: w, status: 200}
// 3. Call next.ServeHTTP(rw, r)
// 4. Print: timestamp, method, path, status code, duration
//
// Format: "15:04:05  POST    /api/shorten → 201  (3ms)"
// ─────────────────────────────────────────
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO
		_ = time.Now
		_ = fmt.Printf
	})
}

// ─────────────────────────────────────────
// CORSMiddleware
// Sets these headers on every response:
//   Access-Control-Allow-Origin:  *
//   Access-Control-Allow-Methods: GET, POST, DELETE, OPTIONS
//   Access-Control-Allow-Headers: Content-Type
//
// If the request method is OPTIONS (preflight),
// respond with 204 No Content and return early.
// Otherwise call next.ServeHTTP(w, r).
// ─────────────────────────────────────────
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO
	})
}
