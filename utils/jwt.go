// utils/jwt.go
// -----------------------------------------------------------------------------
// JWT token generation & validation utilities.
//
// Responsibilities:
//   • GenerateToken(email, userId)
//       - Creates a signed JWT containing:
//            • email (string)
//            • userId (int64)
//            • exp (expiration timestamp)
//
//   • ValidateToken(tokenString)
//       - Parses and verifies token signature
//       - Ensures it hasn't expired
//       - Extracts userId from claims
//
// SECURITY WARNINGS:
//   - secretKey MUST be stored in environment variable for real applications.
//   - NEVER hardcode secrets in source code — this is only okay for small demos.
//   - Token expiration is set to 2 hours.
//   - Ensure token is sent in Authorization header by client.
// -----------------------------------------------------------------------------

package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// DO NOT hardcode this in real systems.
// Use environment variables, Docker secrets, or Vault.
const secretKey = "supersecret"

// -----------------------------------------------------------------------------
// GenerateToken(email, userId)
// Creates a signed JWT string containing:
//   - email   (string)
//   - userId  (int64)
//   - exp     (Unix timestamp for expiration)
//
// jwt.MapClaims is a map[string]interface{} used to store token payload.
// jwt.NewWithClaims requires a signing method (HS256 here).
// -----------------------------------------------------------------------------
func GenerateToken(email string, userId int64) (string, error) {

	// Create JWT payload ("claims")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":  email,
		"userId": userId,
		"exp":    time.Now().Add(time.Hour * 2).Unix(), // Token expires in 2 hours
	})

	// Sign token using secret key and return encoded string.
	return token.SignedString([]byte(secretKey))
}

// -----------------------------------------------------------------------------
// ValidateToken(tokenString)
// Validates a JWT and extracts user ID.
// Steps:
//  1. Parse token and verify signature using secretKey
//  2. Check expiration ("exp" claim)
//  3. Check token validity
//  4. Extract userId and return it
//
// Returns:
//   - userId (int64)
//   - error  (if invalid)
//
// -----------------------------------------------------------------------------
func ValidateToken(tokenString string) (int64, error) {

	// Parse expects:
	//   • token string
	//   • function returning the secret key (for verifying signature)
	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {

		// Ensure token was signed using expected algorithm (HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}

		// Return secret key used for validation
		return []byte(secretKey), nil
	})

	// If parsing failed (malformed token, wrong signature, expired)
	if err != nil {
		return 0, errors.New("Could not parse token")
	}

	// Check whether token has a valid structure and signature
	if !parsedToken.Valid {
		return 0, errors.New("Invalid token")
	}

	// Extract claims (map format)
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Could not parse claims")
	}

	// Extract userId.
	// NOTE: JSON numbers decode as float64, so conversion is required.
	userId := int64(claims["userId"].(float64))

	return userId, nil
}
