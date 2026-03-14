package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	store   := NewStore()
	handler := NewHandler(store)
	mux     := http.NewServeMux()

	mux.HandleFunc("POST /api/shorten",        handler.Shorten)
	mux.HandleFunc("GET /api/links",            handler.ListLinks)
	mux.HandleFunc("GET /api/links/{code}",     handler.GetLink)
	mux.HandleFunc("DELETE /api/links/{code}",  handler.DeleteLink)
	mux.HandleFunc("GET /r/{code}",             handler.Redirect)
	mux.HandleFunc("GET /health",               healthHandler)

	app := LoggingMiddleware(CORSMiddleware(mux))

	port := ":8080"
	fmt.Printf("🔗 URL Shortener running on http://localhost%s\n", port)
	fmt.Println("   POST /api/shorten     → create short link")
	fmt.Println("   GET  /api/links       → list all links")
	fmt.Println("   GET  /r/{code}        → redirect")
	fmt.Println()

	if err := http.ListenAndServe(port, app); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
