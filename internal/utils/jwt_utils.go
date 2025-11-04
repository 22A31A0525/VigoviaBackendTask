package utils

import (
	"log"
	"net/http"
	"strings"

	"Vigovia-Itinerary/internal/services"

	"github.com/golang-jwt/jwt/v5"
)

var JwtKey = services.JwtKey

func VerifyJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" || !strings.HasPrefix(tokenString, "Bearer ") {
			log.Printf("JWT verification failed: missing token")
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		_, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return JwtKey, nil
		})

		if err != nil {
			log.Printf("JWT verification failed: invalid or expired token, error=%v", err)
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		log.Printf("JWT verification successful")
		next.ServeHTTP(w, r)
	})
}

func ExtractUserIDFromToken(r *http.Request) (string, error) {
	tokenString := r.Header.Get("Authorization")
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return JwtKey, nil
	})

	if err != nil {
		log.Printf("JWT extraction failed: error parsing token, error=%v", err)
		return "", err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := claims["user_id"].(string)
		log.Printf("JWT extraction successful: userID=%s", userID)
		return userID, nil
	}

	log.Printf("JWT extraction failed: invalid claims or token")
	return "", err
}
