// Package routers sets up the API routes for the application.
package routers

import (
	"net/http"

	"Vigovia-Itinerary/internal/handlers"
	"Vigovia-Itinerary/internal/utils"

	"github.com/gorilla/mux"
)

// Router_init creates and configures the main router with all API endpoints.
func Router_init() *mux.Router {
	router := mux.NewRouter()
	router_api := router.PathPrefix("/api").Subrouter()
	router_api.HandleFunc("/auth/register", handlers.Register).Methods("POST")
	router_api.HandleFunc("/auth/login", handlers.Login).Methods("POST")
	router_api.Handle("/itineraries", utils.VerifyJWT(http.HandlerFunc(handlers.CreateItinerary))).Methods("POST")
	router_api.Handle("/itineraries", utils.VerifyJWT(http.HandlerFunc(handlers.GetAllItinerariesByUserId))).Methods("GET")
	router_api.Handle("/itineraries/{id}", utils.VerifyJWT(http.HandlerFunc(handlers.UpdateItinerary))).Methods("PUT")
	router_api.Handle("/itineraries/{id}", utils.VerifyJWT(http.HandlerFunc(handlers.DeleteItinerary))).Methods("DELETE")
	router_api.Handle("/itineraries/{id}/generate-pdf", utils.VerifyJWT(http.HandlerFunc(handlers.GeneratePDF))).Methods("POST")
	router.PathPrefix("/output-pdfs/").Handler(http.StripPrefix("/output-pdfs/", http.FileServer(http.Dir("output/"))))

	return router
}
