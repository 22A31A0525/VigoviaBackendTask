package storage

import (
	"log"
	"sync"

	"Vigovia-Itinerary/internal/models"
)

var (
	users = make(map[string]models.User)
	mu    sync.RWMutex
)

func SaveUser(u models.User) {
	log.Printf("Saving user: email=%s, userID=%s", u.Email, u.ID)
	mu.Lock()
	users[u.Email] = u
	mu.Unlock()
	log.Printf("User saved successfully: email=%s", u.Email)
}

func GetUserByEmail(email string) (models.User, bool) {
	log.Printf("Retrieving user by email: %s", email)
	mu.RLock()
	defer mu.RUnlock()
	u, exists := users[email]
	if exists {
		log.Printf("User retrieved successfully: email=%s, userID=%s", email, u.ID)
	} else {
		log.Printf("User not found: email=%s", email)
	}
	return u, exists
}
