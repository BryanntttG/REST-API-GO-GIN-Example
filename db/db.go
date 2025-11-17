package db

import (
	"database/sql"
	"log"

	"example.com/rest-api/db/sqlc" // <-- IMPORTANT: import generated sqlc package
	_ "github.com/lib/pq"
)

// DB is the raw SQL database connection (used under the hood)
var DB *sql.DB

// Queries is the sqlc-generated query interface (type-safe DB access)
var Queries *sqlc.Queries

func InitDB() {
	// Connection string for PostgreSQL
	connStr := "postgres://rest:restpw@10.0.0.199:5432/restdb?sslmode=disable"

	var err error

	// Open database connection
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Could not connect to Postgres:", err)
	}

	// Verify database connection
	if err = DB.Ping(); err != nil {
		log.Fatal("Could not ping Postgres:", err)
	}

	// Initialize sqlc Queries struct
	Queries = sqlc.New(DB)

	log.Println("Connected to PostgreSQL successfully!")
}
