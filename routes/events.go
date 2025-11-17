package routes

import (
	"net/http"
	"strconv"
	"time"

	"example.com/rest-api/db"
	"example.com/rest-api/db/sqlc"
	"github.com/gin-gonic/gin"
)

func getEvents(c *gin.Context) {
	events, err := db.Queries.GetAllEvents(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch events"})
		return
	}
	c.JSON(http.StatusOK, events)
}

func getEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	event, err := db.Queries.GetEventByID(c, int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	c.JSON(http.StatusOK, event)
}

func createEvent(c *gin.Context) {
	var req struct {
		Name        string    `json:"name"`
		Description string    `json:"description"`
		Location    string    `json:"location"`
		DateTime    time.Time `json:"dateTime"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event data"})
		return
	}

	userId := c.GetInt64("userId")

	event, err := db.Queries.CreateEvent(c, sqlc.CreateEventParams{
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
		Datetime:    req.DateTime,
		UserID:      int32(userId),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create event"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"event": event})
}

func updateEvent(c *gin.Context) {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}
	id := int32(id64)

	current, err := db.Queries.GetEventByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	userId := c.GetInt64("userId")

	// Ownership check (plain int32 now)
	if current.UserID != int32(userId) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized"})
		return
	}

	var req struct {
		Name        string    `json:"name"`
		Description string    `json:"description"`
		Location    string    `json:"location"`
		DateTime    time.Time `json:"dateTime"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid data"})
		return
	}

	err = db.Queries.UpdateEvent(c, sqlc.UpdateEventParams{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
		Datetime:    req.DateTime,
		UserID:      int32(userId),
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event updated!"})
}

func deleteEvent(c *gin.Context) {
	idInt, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}
	id := int32(idInt)

	event, err := db.Queries.GetEventByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	userId := c.GetInt64("userId")

	// Ownership check
	if event.UserID != int32(userId) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized"})
		return
	}

	err = db.Queries.DeleteEvent(c, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event deleted!"})
}
