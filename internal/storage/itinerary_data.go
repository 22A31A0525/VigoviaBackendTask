package storage

import (
	"log"
	"sync"

	"Vigovia-Itinerary/internal/models"
)

var (
	itineraries = make(map[string]models.Itinerary)
	muIt        sync.RWMutex
)

func SaveItinerary(it models.Itinerary) {
	log.Printf("Saving itinerary: itineraryID=%s, userID=%s", it.ID, it.UserID)
	muIt.Lock()
	itineraries[it.ID] = it
	muIt.Unlock()
	log.Printf("Itinerary saved successfully: itineraryID=%s", it.ID)
}

func GetItinerary(id string) (models.Itinerary, bool) {
	log.Printf("Retrieving itinerary: itineraryID=%s", id)
	muIt.RLock()
	defer muIt.RUnlock()
	it, ok := itineraries[id]
	if ok {
		log.Printf("Itinerary retrieved successfully: itineraryID=%s, userID=%s", id, it.UserID)
	} else {
		log.Printf("Itinerary not found: itineraryID=%s", id)
	}
	return it, ok
}

func GetAllItineraries(userID string) []models.Itinerary {
	log.Printf("Retrieving all itineraries for userID=%s", userID)
	muIt.RLock()
	defer muIt.RUnlock()
	var userIts []models.Itinerary
	for _, it := range itineraries {
		if it.UserID == userID {
			userIts = append(userIts, it)
		}
	}
	log.Printf("Retrieved %d itineraries for userID=%s", len(userIts), userID)
	return userIts

}

func DeleteItinerary(id string) {
	log.Printf("Deleting itinerary: itineraryID=%s", id)
	muIt.Lock()
	delete(itineraries, id)
	muIt.Unlock()
	log.Printf("Itinerary deleted successfully: itineraryID=%s", id)
}
