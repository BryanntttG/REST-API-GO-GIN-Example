// routes/routes.go
// -----------------------------------------------------------------------------
// Central route registration file.
// This is where all HTTP endpoints are defined and grouped.
//
// Responsibilities:
//   - Define public routes (signup, login, GET events)
//   - Define protected routes (create/update/delete/register event)
//   - Attach authentication middleware to protected routes
//   - Organize API routes cleanly using Gin route groups
//
// NOTE:
// Gin route groups allow applying middleware to multiple endpoints
// without repeating the configuration.
// -----------------------------------------------------------------------------

package routes

import (
	"example.com/rest-api/middlewares"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes attaches all API endpoints to the Gin server instance.
func RegisterRoutes(server *gin.Engine) {

	// -------------------------------------------------------------------------
	// PUBLIC ROUTES (NO AUTH REQUIRED)
	// -------------------------------------------------------------------------

	// Anyone can view events:
	server.GET("/events", getEvents)    // List all events
	server.GET("/events/:id", getEvent) // Retrieve event by ID

	// User signup & login:
	server.POST("/signup", signup) // Create a new user account
	server.POST("/login", login)   // Login and receive JWT token

	// -------------------------------------------------------------------------
	// PROTECTED ROUTES (AUTH REQUIRED)
	// -------------------------------------------------------------------------
	// We create a route group and attach the middleware to it.
	// All routes under this group require a valid JWT.
	// Middlewares.Authenticate extracts:
	//   - Authorization header
	//   - Validates JWT
	//   - Injects userId into the request context
	// -------------------------------------------------------------------------

	authenticated := server.Group("/")

	// Attach authentication middleware
	authenticated.Use(middlewares.Authenticate)

	// Event management (create, update, delete)
	authenticated.POST("/events", createEvent)       // Create event
	authenticated.PUT("/events/:id", updateEvent)    // Edit existing event
	authenticated.DELETE("/events/:id", deleteEvent) // Remove event

	// User event registrations
	authenticated.POST("/events/:id/register", registerForEvent)     // Register user for event
	authenticated.DELETE("/events/:id/register", cancelRegistration) // Cancel registration
}
