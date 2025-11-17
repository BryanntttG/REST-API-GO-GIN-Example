// routes/users.go
// -----------------------------------------------------------------------------
// All user-related routes.
// Handles:
//   - POST /signup → Create new user (hash password, store in DB)
//   - POST /login  → Validate credentials + return JWT token
//
// This file coordinates:
//   - JSON parsing
//   - Model-level validation and DB operations
//   - Password hashing (utils/hash.go)
//   - JWT token generation (utils/jwt.go)
// -----------------------------------------------------------------------------
//
// SECURITY NOTES:
//   • Passwords are NEVER stored as plain text.
//   • bcrypt hashing is performed using utils.HashPassword.
//   • JWT contains userId + email and expires in 2 hours.
//   • login does NOT set a cookie by default — returns token in JSON.
//
// -----------------------------------------------------------------------------

package routes

import (
	"net/http"

	"example.com/rest-api/models"
	"example.com/rest-api/utils"
	"github.com/gin-gonic/gin"
)

// -----------------------------------------------------------------------------
// POST /signup
// Creates a new user account.
// -----------------------------------------------------------------------------
func signup(context *gin.Context) {
	var user models.User

	// Parse incoming JSON request body into user struct.
	// If the JSON is malformed or missing required fields, ShouldBindJSON fails.
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse data",
		})
		return
	}

	// Save() handles:
	//   • password hashing (bcrypt)
	//   • INSERT INTO users(...)
	//   • populating user.ID
	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not save user",
		})
		return
	}

	// Success — return the user (email + ID, never password)
	context.JSON(http.StatusCreated, gin.H{
		"message": "User created!",
		"user":    user,
	})
}

// -----------------------------------------------------------------------------
// POST /login
// Validates email+password and returns a signed JWT token.
// -----------------------------------------------------------------------------
func login(context *gin.Context) {
	var user models.User

	// Parse email + password from request
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse data",
		})
		return
	}

	// ValidateCredentials verifies:
	//   • email exists
	//   • password matches stored bcrypt hash
	//   • fills user.ID and user.Email with DB values if login succeeds
	err = user.ValidateCredentials()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Invalid credentials",
		})
		return
	}

	// Generate JWT token using:
	//   email   → embedded inside token claims
	//   user.ID → used later to authorize operations
	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not generate token",
		})
		return
	}

	// Return JWT token to the client for later use.
	// The client must store it and send it with every authenticated request
	// inside the Authorization header.
	context.JSON(http.StatusOK, gin.H{
		"token":   token,
		"message": "Login successful!",
	})
}
