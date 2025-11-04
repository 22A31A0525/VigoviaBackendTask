package services

import (
	"errors"
	"log"
	"time"

	"Vigovia-Itinerary/internal/models"
	"Vigovia-Itinerary/internal/storage"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var JwtKey = []byte("404E635266556A586E32723538782F413F4428472B4B6250645367566B5970337336763979244226452948404D6351655468576D5A7134743777217A25432A462D4A2B4D625167556A586E32723538782F413F4428472B4B6250645367566B5970337336763979244226452948404D6351655468576D5A7134743777217A25432A462D4A")

func RegisterUser(name, email, password string) (models.UserCreateResponse, error) {

	log.Printf("Starting user registration for email: %s", email)
	_, exists := storage.GetUserByEmail(email)
	if exists {
		log.Printf("Registration failed: email %s already exists", email)
		return models.UserCreateResponse{Email: email, Status: "Email Already Taken"}, errors.New("email already registered")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := models.User{
		ID:       uuid.NewString(),
		Name:     name,
		Email:    email,
		Password: string(hashed),
	}

	storage.SaveUser(user)
	log.Printf("User registered successfully: email=%s, id=%s", email, user.ID)
	return models.UserCreateResponse{Email: email, Status: "Account Created"}, nil
}

func LoginUser(email, password string) (string, error) {
	user, exists := storage.GetUserByEmail(email)
	if !exists {
		return "", errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, _ := token.SignedString(JwtKey)
	return tokenString, nil
}
