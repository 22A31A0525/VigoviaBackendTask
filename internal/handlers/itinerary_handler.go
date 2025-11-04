// Package handlers contains HTTP request handlers for authentication and itinerary operations.
package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"Vigovia-Itinerary/internal/models"
	"Vigovia-Itinerary/internal/services"
	"Vigovia-Itinerary/internal/storage"
	"Vigovia-Itinerary/internal/utils"

	"github.com/gorilla/mux"
)

// CreateItinerary handles creating a new itinerary for the authenticated user.
func CreateItinerary(w http.ResponseWriter, r *http.Request) {
	log.Printf("CreateItinerary request received: method=%s, path=%s", r.Method, r.URL.Path)
	userID, err := utils.ExtractUserIDFromToken(r)
	if err != nil {
		log.Printf("CreateItinerary failed: unauthorized access, error=%v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var it models.CreateItinerary
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		log.Printf("CreateItinerary failed: invalid JSON for userID=%s, error=%v", userID, err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	saved := services.CreateItinerary(it, userID)
	log.Printf("Itinerary created successfully: userID=%s, itineraryID=%s", userID, saved.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(saved)
}

// GetAllItinerariesByUserId retrieves all itineraries for the authenticated user.
func GetAllItinerariesByUserId(w http.ResponseWriter, r *http.Request) {
	log.Printf("GetAllItinerariesByUserId request received: method=%s, path=%s", r.Method, r.URL.Path)
	userID, err := utils.ExtractUserIDFromToken(r)
	if err != nil {
		log.Printf("GetAllItinerariesByUserId failed: unauthorized access, error=%v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	itineraries := services.GetAllItinerariesByUser(userID)
	log.Printf("Retrieved %d itineraries for userID=%s", len(itineraries), userID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(itineraries)

}

// UpdateItinerary handles updating an existing itinerary for the authenticated user.
func UpdateItinerary(w http.ResponseWriter, r *http.Request) {
	log.Printf("UpdateItinerary request received: method=%s, path=%s", r.Method, r.URL.Path)
	userID, err := utils.ExtractUserIDFromToken(r)
	if err != nil {
		log.Printf("UpdateItinerary failed: unauthorized access, error=%v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	itineraryID := vars["id"]
	log.Printf("UpdateItinerary: attempting to update itineraryID=%s for userID=%s", itineraryID, userID)

	existing, found := storage.GetItinerary(itineraryID)
	if !found {
		log.Printf("UpdateItinerary failed: itinerary not found, itineraryID=%s", itineraryID)
		http.Error(w, "Itinerary not found", http.StatusNotFound)
		return
	}

	// Make sure the itinerary belongs to the same user
	if existing.UserID != userID {
		log.Printf("UpdateItinerary failed: forbidden access, itineraryID=%s belongs to userID=%s, requested by userID=%s", itineraryID, existing.UserID, userID)
		http.Error(w, "You are not allowed to modify this itinerary", http.StatusForbidden)
		return
	}

	var updatedReq models.CreateItinerary
	if err := json.NewDecoder(r.Body).Decode(&updatedReq); err != nil {
		log.Printf("UpdateItinerary failed: invalid JSON for userID=%s, itineraryID=%s, error=%v", userID, itineraryID, err)
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	// Call service to build the updated itinerary
	updated := services.UpdateItinerary(existing, updatedReq)

	// Save back to storage
	storage.SaveItinerary(updated)

	log.Printf("Itinerary updated successfully: userID=%s, itineraryID=%s", userID, itineraryID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

// DeleteItinerary handles deleting an itinerary for the authenticated user.
func DeleteItinerary(w http.ResponseWriter, r *http.Request) {
	log.Printf("DeleteItinerary request received: method=%s, path=%s", r.Method, r.URL.Path)
	userID, err := utils.ExtractUserIDFromToken(r)
	if err != nil {
		log.Printf("DeleteItinerary failed: unauthorized access, error=%v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	itineraryID := vars["id"]
	log.Printf("DeleteItinerary: attempting to delete itineraryID=%s for userID=%s", itineraryID, userID)

	existing, found := storage.GetItinerary(itineraryID)
	if !found {
		log.Printf("DeleteItinerary failed: itinerary not found, itineraryID=%s", itineraryID)
		http.Error(w, "Itinerary not found", http.StatusNotFound)
		return
	}

	if existing.UserID != userID {
		log.Printf("DeleteItinerary failed: forbidden access, itineraryID=%s belongs to userID=%s, requested by userID=%s", itineraryID, existing.UserID, userID)
		http.Error(w, "You are not allowed to delete this itinerary", http.StatusForbidden)
		return
	}

	storage.DeleteItinerary(itineraryID)

	log.Printf("Itinerary deleted successfully: userID=%s, itineraryID=%s", userID, itineraryID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Itinerary deleted successfully",
	})
}

// GeneratePDF handles generating a PDF for the specified itinerary.
func GeneratePDF(w http.ResponseWriter, r *http.Request) {
	log.Printf("GeneratePDF request received: method=%s, path=%s", r.Method, r.URL.Path)
	userID, err := utils.ExtractUserIDFromToken(r)
	if err != nil {
		log.Printf("GeneratePDF failed: unauthorized access, error=%v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	itineraryID := vars["id"]
	log.Printf("GeneratePDF: attempting to generate PDF for itineraryID=%s, userID=%s", itineraryID, userID)

	it, found := storage.GetItinerary(itineraryID)
	if !found {
		log.Printf("GeneratePDF failed: itinerary not found, itineraryID=%s", itineraryID)
		http.Error(w, "Itinerary not found", http.StatusNotFound)
		return
	}

	if it.UserID != userID {
		log.Printf("GeneratePDF failed: forbidden access, itineraryID=%s belongs to userID=%s, requested by userID=%s", itineraryID, it.UserID, userID)
		http.Error(w, "You are not allowed to access this itinerary", http.StatusForbidden)
		return
	}

	path, err := services.GenerateItineraryPDF(it)
	if err != nil {
		log.Printf("GeneratePDF failed: PDF generation error for itineraryID=%s, userID=%s, error=%v", itineraryID, userID, err)
		http.Error(w, "Failed to generate PDF", http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("itinerary_%s.pdf", itineraryID)
	log.Printf("PDF generated location: userID=%s, itineraryID=%s, path=%s", userID, itineraryID, path)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "PDF generated successfully",
		"pdf_url": fmt.Sprintf("http://localhost:8080/output-pdfs/%s", filename),
	})
}
