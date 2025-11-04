// Package main starts the Vigovia Itinerary API server.
package main

import (
	"log"
	"net/http"

	"Vigovia-Itinerary/internal/routers"
)

// main initializes and starts the HTTP server on port 8080.
func main() {
	log.Println("server started at port 8080")
	http.ListenAndServe(":8080", routers.Router_init())
}
