package router

import (
	"net/http"

	"github.com/lianoi/server-go/internal/handlers"
)

// New builds the HTTP router with all routes and their handler functions.
func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.HealthCheckHandlerFunc)
	mux.HandleFunc("GET /items", handlers.GetItemsHandlerFunc)
	mux.HandleFunc("POST /item", handlers.CreateItemHandlerFunc)
	return mux
}
