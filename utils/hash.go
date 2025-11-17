// utils/hash.go
// -----------------------------------------------------------------------------
// Password hashing & verification utilities.
//
// Responsibilities:
//   • Securely hash passwords using bcrypt before storing them in DB.
//   • Compare raw passwords with bcrypt hashes during login.
//
// SECURITY NOTES:
//   - bcrypt automatically salts passwords (prevents rainbow table attacks).
//   - Cost factor is currently 14 (strong but slower). Adjust depending on:
//         • CPU performance
//         • expected authentication load
//   - NEVER store plaintext passwords in any database.
//   - NEVER compare passwords manually — always use bcrypt.
//
// -----------------------------------------------------------------------------

package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword receives a plain-text password and returns a bcrypt hash.
// bcrypt.GenerateFromPassword:
//   - Automatically generates a secure salt.
//   - Uses the cost factor (14 here) to determine hashing complexity.
//   - Higher cost = slower = more secure.
//   - Result stored as []byte (converted to string for DB storage).
func HashPassword(password string) (string, error) {
	// Generate bcrypt hash with cost=14
	bcryptedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)

	// Convert resulting []byte into string for database storage.
	return string(bcryptedPassword), err
}

// CheckPasswordHash compares a plain-text password with a bcrypt hash.
// Returns true if:
//   - hash belongs to the password
//   - bcrypt comparison does NOT return an error
//
// bcrypt.CompareHashAndPassword performs constant-time comparison,
// making it resistant to timing attacks.
func CheckPasswordHash(password, hash string) bool {
	// bcrypt compares hashed password from DB with raw password input.
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	// If err == nil, the password is correct.
	return err == nil
}
