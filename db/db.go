// db.go
// --------------------------------------------------------------------
// Database setup & initialization logic.
// Responsible for:
//   - Opening SQLite connection (api.db)
//   - Creating required tables (users, events, registrations)
//   - Exposing a global *sql.DB instance
//
// WARNING:
//   Using a global DB variable is acceptable for small apps,
//   but larger systems should use dependency injection.
// --------------------------------------------------------------------

package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3" // SQLite driver is imported for side-effects only
)

// DB is the shared global database connection.
// Every model uses this to execute SQL queries.
var DB *sql.DB

// InitDB initializes the SQLite database connection
// and creates all required tables if missing.
func InitDB() {
	var err error

	// sql.Open does NOT create a real connection yet — Ping() does.
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		log.Fatal("Could not connect to database:", err)
	}

	// Ensures that the DB file is accessible and ready.
	if err = DB.Ping(); err != nil {
		log.Fatal("Could not ping database:", err)
	}

	// Creates tables if they don't already exist.
	createTables()

	// Connection pooling settings:
	DB.SetMaxOpenConns(10) // Max open connections
	DB.SetMaxIdleConns(5)  // Max idle connections
}

// createTables runs SQL statements to create application tables.
// SQLite ignores "IF NOT EXISTS" if the tables already exist.
func createTables() {

	// --------------------------
	// USERS TABLE
	// --------------------------
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	);`
	_, err := DB.Exec(createUsersTable)
	if err != nil {
		panic("Could not create users table:")
	}

	// --------------------------
	// EVENTS TABLE
	// --------------------------
	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		datetime DATETIME NOT NULL,
		user_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`
	_, err = DB.Exec(createEventsTable)
	if err != nil {
		log.Fatal("Could not create events table:", err)
	}

	// --------------------------
	// REGISTRATIONS TABLE
	// (Many-to-many: users ↔ events)
	// --------------------------
	createRegistrationTable := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		event_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (event_id) REFERENCES events(id)
	);`
	_, err = DB.Exec(createRegistrationTable)
	if err != nil {
		panic("Could not create registrations table.")
	}
}
