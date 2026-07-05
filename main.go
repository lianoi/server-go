package main

import (
	"log"
	"net/http"
	"os"

	"github.com/lianoi/server-go/internal/handlers"
)

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.HealthCheckHandlerFunc)
	mux.HandleFunc("GET /items", handlers.GetItemsHandlerFunc)
	mux.HandleFunc("POST /item", handlers.CreateItemHandlerFunc)

	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
