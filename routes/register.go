// routes/register.go
// -----------------------------------------------------------------------------
// Routes related to EVENT REGISTRATION.
// These routes allow authenticated users to:
//   - POST   /events/:id/register   → Register for an event
//   - DELETE /events/:id/register   → Cancel registration
//
// Both routes require JWT authentication.
// The userId is pulled from the JWT via middleware and injected into the context.
//
// Logic flow:
//   1. Extract userId from JWT (middleware)
//   2. Parse event ID from URL
//   3. Validate event ID or fetch event
//   4. Insert or delete record in registrations table
// -----------------------------------------------------------------------------

package routes

import (
	"net/http"
	"strconv"

	"example.com/rest-api/db"
	"example.com/rest-api/db/sqlc"
	"github.com/gin-gonic/gin"
)

// -----------------------------------------------------------------------------
// POST /events/:id/register
// Allows a logged-in user to register for a specific event.
// -----------------------------------------------------------------------------
// func registerForEvent(context *gin.Context) {

// 	// Extract userId (injected by Authenticate middleware)
// 	userId := context.GetInt64("userId")

// 	// Convert event ID from URL (string) → int64
// 	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
// 	if err != nil {
// 		// Bad URL parameter → user input error
// 		context.JSON(http.StatusBadRequest, gin.H{
// 			"message": "Invalid event ID",
// 		})
// 		return
// 	}

// 	// Check if event exists before trying to register
// 	event, err := models.GetEventByID(eventId)
// 	if err != nil {
// 		// Event not found
// 		context.JSON(http.StatusInternalServerError, gin.H{
// 			"message": "Could not fetch event",
// 		})
// 		return
// 	}

// 	// Attempt to insert registration row
// 	err = event.Register(userId)
// 	if err != nil {
// 		context.JSON(http.StatusInternalServerError, gin.H{
// 			"message": "Could not register user for event",
// 		})
// 		return
// 	}

//		context.JSON(http.StatusCreated, gin.H{
//			"message": "User registered for event successfully",
//		})
//	}
func registerForEvent(c *gin.Context) {
	userId := c.GetInt64("userId")

	eventId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	err = db.Queries.RegisterForEvent(c, sqlc.RegisterForEventParams{
		UserID:  int32(userId),
		EventID: int32(eventId),
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not register"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Registered!"})
}

// -----------------------------------------------------------------------------
// DELETE /events/:id/register
// Allows a logged-in user to cancel their own registration.
// -----------------------------------------------------------------------------
// func cancelRegistration(context *gin.Context) {

// 	// Extract userId from JWT
// 	userId := context.GetInt64("userId")

// 	// Parse event ID from URL
// 	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
// 	if err != nil {
// 		context.JSON(http.StatusBadRequest, gin.H{
// 			"message": "Invalid event ID",
// 		})
// 		return
// 	}

// 	// Create a temporary event struct with only the ID set.
// 	// No need to fetch event from DB for cancellation.
// 	var event models.Event
// 	event.ID = eventId

// 	// Perform deletion from registrations table
// 	err = event.CancelRegistration(userId)
// 	if err != nil {
// 		context.JSON(http.StatusInternalServerError, gin.H{
// 			"message": "Could not cancel registration for event",
// 		})
// 		return
// 	}

//		context.JSON(http.StatusOK, gin.H{
//			"message": "User registration cancelled for event successfully",
//		})
//	}
func cancelRegistration(c *gin.Context) {
	userId := c.GetInt64("userId")

	eventIdInt, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}
	eventId := int32(eventIdInt)

	err = db.Queries.CancelRegistration(c, sqlc.CancelRegistrationParams{
		UserID:  int32(userId),
		EventID: eventId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not cancel"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registration cancelled"})
}
