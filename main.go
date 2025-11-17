// main.go
// -------------------------------------------------------------
// Entry point of the REST API application.
// This file:
//   1. Initializes the SQLite database connection.
//   2. Creates a Gin server instance.
//   3. Registers all API routes (public + authenticated).
//   4. Starts the HTTP server on port :8080.
// -------------------------------------------------------------

package main

import (
	"example.com/rest-api/db"
	"example.com/rest-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize SQLite database connection.
	// - Opens api.db file (creates it if it doesn't exist)
	// - Creates required tables (users, events, registrations)
	// - Sets connection pooling settings
	db.InitDB()

	// gin.Default():
	//  - Creates a Gin router with:
	//      * Logger middleware   (logs every request)
	//      * Recovery middleware (prevents crashes)
	//  - Sets up basic HTTP server behavior
	server := gin.Default()

	// Registers all API route handlers.
	// This includes:
	//   - GET /events
	//   - POST /signup
	//   - POST /login
	//   - Authenticated routes (create/update/delete/register event)
	routes.RegisterRoutes(server)

	// Starts the HTTP server on port 8080.
	// Visit: http://localhost:8080
	server.Run(":8080")
}
