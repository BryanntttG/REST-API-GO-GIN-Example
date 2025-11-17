// models/user.go
// -------------------------------------------------------------------
// User model + database-related methods.
// Responsibilities:
//   - Define the User struct used in JSON + DB operations.
//   - Insert a new user into the database (with hashed password).
//   - Validate login credentials by comparing the provided password
//     against the stored bcrypt hash.
// -------------------------------------------------------------------

package models

import (
	"errors"

	"example.com/rest-api/db"
	"example.com/rest-api/utils"
)

// User struct represents a single user record in your system
// and maps to a row in the "users" table.
type User struct {
	ID       int64  `json:"id"`                          // Auto-incremented primary key from SQLite
	Email    string `json:"email" binding:"required"`    // User email (required in incoming JSON)
	Password string `json:"password" binding:"required"` // Plain-text password in incoming JSON; stored as hash in DB
}

// Save inserts a new user into the "users" table.
// It also hashes the password before storing it.
func (u *User) Save() error {
	// SQL INSERT with placeholders (?) for parameterized queries,
	// protects against SQL injection.
	query := "INSERT INTO users (email, password) VALUES (?, ?)"

	// Prepare the SQL statement once, then execute with concrete values.
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		// If statement preparation fails (syntax error, DB closed, etc.), return the error.
		return err
	}
	// Ensure statement resources are released once we're done.
	defer stmt.Close()

	// Hash the plain-text password from the request before saving.
	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		// If hashing fails for any reason, stop and return the error.
		return err
	}

	// Execute the INSERT with the email and hashed password.
	result, err := stmt.Exec(u.Email, hashedPassword)
	if err != nil {
		// Common reasons: UNIQUE constraint violation on email, DB issues.
		return err
	}

	// Replace the plain-text password on the struct with the hashed one
	// so it never lives in memory longer than necessary.
	u.Password = hashedPassword

	// Retrieve the auto-generated user ID from the INSERT.
	userID, err := result.LastInsertId()
	if err != nil {
		// If for some reason the ID cannot be retrieved, still return the error.
		return err
	}

	// Store the generated ID back on the struct so the caller
	// has a fully-populated User object.
	u.ID = userID

	// No errors -> success.
	return nil
}

// ValidateCredentials checks whether the provided email + password
// match a stored user in the database.
// It:
//  1. Looks up the user by email.
//  2. Retrieves the stored bcrypt hash.
//  3. Compares the provided password with the stored hash.
//  4. Fills u.ID and u.Email if successful.
func (u *User) ValidateCredentials() error {
	// Look up the user by email. We pull:
	//   - id     → into u.ID
	//   - email  → into u.Email
	//   - password hash → into retrievePassword
	query := "SELECT id, email, password FROM users WHERE email = ?"

	// QueryRow expects at most one row; if none found, Scan will error.
	row := db.DB.QueryRow(query, u.Email)

	var retrievePassword string

	// Scan copies the columns from the single returned row into the
	// provided destinations. Order MUST match the SELECT columns.
	err := row.Scan(&u.ID, &u.Email, &retrievePassword)
	if err != nil {
		// If no user is found or a DB error occurs, we propagate the error
		// (caller will treat it as invalid credentials or server issue).
		return err
	}

	// Compare the plain-text password in u.Password with the stored hash.
	passwordIsValid := utils.CheckPasswordHash(u.Password, retrievePassword)
	if !passwordIsValid {
		// Password did not match the hash -> authentication fails.
		return errors.New("Credentials Invalid!")
	}

	// If we get here, email exists and password is correct.
	return nil
}
