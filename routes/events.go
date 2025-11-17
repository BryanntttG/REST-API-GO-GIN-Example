// routes/events.go
// -----------------------------------------------------------------------------
// Routes that handle CRUD operations for events:
//   - GET /events
//   - GET /events/:id
//   - POST /events              (auth required)
//   - PUT /events/:id           (auth + owner only)
//   - DELETE /events/:id        (auth + owner only)
//
// Each route:
//   - Extracts data from URL or JSON body
//   - Calls functions in models/event.go
//   - Sends an HTTP response back to the client
//
// NOTE:
// All write operations (POST, PUT, DELETE) require authentication.
// Ownership is enforced by checking event.UserID vs the JWT's userId.
// -----------------------------------------------------------------------------

package routes

import (
	"net/http"
	"strconv"

	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

// -----------------------------------------------------------------------------
// GET /events
// Retrieves ALL events from the database.
// -----------------------------------------------------------------------------
func getEvents(context *gin.Context) {
	// Fetch all events from DB
	events, err := models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not retrieve events",
		})
		return
	}

	// Return list of events
	context.JSON(http.StatusOK, events)
}

// -----------------------------------------------------------------------------
// GET /events/:id
// Retrieves a SINGLE event by its ID.
// -----------------------------------------------------------------------------
func getEvent(context *gin.Context) {

	// Convert ID string to int64.
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid event ID",
		})
		return
	}

	// Load event using model function.
	event, err := models.GetEventByID(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Event not found",
		})
		return
	}

	// Return the event
	context.JSON(http.StatusOK, event)
}

// -----------------------------------------------------------------------------
// POST /events         (AUTH REQUIRED)
// Creates a new event. Event.UserID is taken from JWT.
// -----------------------------------------------------------------------------
func createEvent(context *gin.Context) {
	var event models.Event

	// Parse incoming JSON body into event struct
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse data",
		})
		return
	}

	// Read JWT userId from middleware.
	userId := context.GetInt64("userId")

	// Assign the creator (owner) of the event
	event.UserID = userId

	// Save new event into DB.
	err = event.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not save event",
		})
		return
	}

	context.JSON(http.StatusCreated, gin.H{
		"message": "Event created!",
		"event":   event,
	})
}

// -----------------------------------------------------------------------------
// PUT /events/:id      (AUTH + OWNER REQUIRED)
// Updates an existing event. Only the creator can update it.
// -----------------------------------------------------------------------------
func updateEvent(context *gin.Context) {

	// Convert URL ID → integer
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid event ID",
		})
		return
	}

	// Load existing event to verify it exists AND get UserID owner.
	event, err := models.GetEventByID(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not retrieve event",
		})
		return
	}

	// USER ID from JWT
	userId := context.GetInt64("userId")

	// Ownership check: only creator can modify
	if event.UserID != userId {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Not Authorized to update event.",
		})
		return
	}

	// Parse JSON into new struct containing the updated fields.
	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse data",
		})
		return
	}

	// ID must be assigned manually because ShouldBindJSON doesn't include it.
	updatedEvent.ID = eventId

	// Perform update in DB.
	err = updatedEvent.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not update event",
		})
		return
	}

	// Successful update
	context.JSON(http.StatusOK, gin.H{
		"message": "Event updated!",
		"event":   updatedEvent,
	})
}

// -----------------------------------------------------------------------------
// DELETE /events/:id     (AUTH + OWNER REQUIRED)
// Deletes an event if the authenticated user is the creator.
// -----------------------------------------------------------------------------
func deleteEvent(context *gin.Context) {

	// Parse URL parameter "id"
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid event ID",
		})
		return
	}

	// Load event to compare ownership
	event, err := models.GetEventByID(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not retrieve event",
		})
		return
	}

	// Get logged-in user's ID
	userId := context.GetInt64("userId")

	// Only allow deletion if user owns event
	if event.UserID != userId {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Not Authorized to delete event.",
		})
		return
	}

	// Perform deletion
	err = event.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not delete event",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Event deleted!",
	})
}
