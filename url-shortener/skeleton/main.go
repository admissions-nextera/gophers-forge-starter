package main

import (
	"fmt"
	"log"
	"net/http"
)

// ─────────────────────────────────────────
// main — Wire everything together
//
// Steps:
// 1. Create the store:   store := NewStore()
// 2. Create the handler: handler := NewHandler(store)
// 3. Create the mux:     mux := http.NewServeMux()
//
// 4. Register these routes on mux:
//    POST   /api/shorten          → handler.Shorten
//    GET    /api/links            → handler.ListLinks
//    GET    /api/links/{code}     → handler.GetLink
//    DELETE /api/links/{code}     → handler.DeleteLink
//    GET    /r/{code}             → handler.Redirect
//    GET    /health               → healthHandler
//
// 5. Chain middleware:
//    app := LoggingMiddleware(CORSMiddleware(mux))
//
// 6. Print a startup banner (see format below)
//
// 7. Start the server:
//    if err := http.ListenAndServe(":8080", app); err != nil {
//        log.Fatalf("server failed: %v", err)
//    }
// ─────────────────────────────────────────

func main() {
	// TODO: implement the steps above

	// Startup banner format (print this after wiring routes):
	// 🔗 URL Shortener running on http://localhost:8080
	//    POST /api/shorten     → create short link
	//    GET  /api/links       → list all links
	//    GET  /r/{code}        → redirect

	_ = fmt.Println
	_ = log.Fatalf
	_ = http.NewServeMux
}
