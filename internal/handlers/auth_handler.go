// Package handlers contains HTTP request handlers for authentication and itinerary operations.
package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"Vigovia-Itinerary/internal/models"
	"Vigovia-Itinerary/internal/services"
)

// UserRegisterRequest represents the request payload for user registration.
type UserRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UserLoginRequest represents the request payload for user login.
type UserLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register handles user registration requests.
func Register(w http.ResponseWriter, r *http.Request) {
	log.Printf("Register request received: method=%s, path=%s", r.Method, r.URL.Path)
	var req UserRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Invalid request body: %v", err)
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	user, err := services.RegisterUser(req.Name, req.Email, req.Password)
	if err != nil {
		if err.Error() == "Email already registered" {
			log.Printf("Registration failed: email %s already registered", req.Email)
			http.Error(w, err.Error(), http.StatusConflict)
		} else {
			log.Printf("Registration failed: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	log.Printf("User registered successfully: email=%s", req.Email)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// Login handles user login requests and returns a JWT token.
func Login(w http.ResponseWriter, r *http.Request) {
	var req models.UserLoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	token, err := services.LoginUser(req.Email, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
