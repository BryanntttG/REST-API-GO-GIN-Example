// middlewares/auth.go
// -----------------------------------------------------------------------------
// Authentication middleware for protecting API routes.
//
// Responsibilities:
//   • Read the JWT token from the "Authorization" header.
//   • Validate the token using utils.ValidateToken.
//   • Extract the userId from the token claims.
//   • Inject userId into Gin's context for route handlers.
//   • Reject requests without valid tokens.
//
// HOW IT WORKS:
//
//   Incoming request → Authenticate() → route handler
//
//   If token invalid/missing:
//       Abort request and return 401 Unauthorized.
//   If token valid:
//       context.Set("userId", <id>)
//       context.Next() → continue to handler.
//
// NOTES:
//   - This middleware must be attached to routes using:
//        authenticated.Use(middlewares.Authenticate)
//   - Token must be sent as:
//        Authorization: <token>
//     (No validation for Bearer prefix is implemented; could be added.)
// -----------------------------------------------------------------------------

package middlewares

import (
	"net/http"

	"example.com/rest-api/utils"
	"github.com/gin-gonic/gin"
)

func Authenticate(context *gin.Context) {
	// -------------------------------------------------------------------------
	// STEP 1 — Read token from Authorization header
	// -------------------------------------------------------------------------
	token := context.Request.Header.Get("Authorization")

	// If no token provided → reject immediately
	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized: Missing token",
		})
		return
	}

	// -------------------------------------------------------------------------
	// STEP 2 — Validate the token
	//   This checks:
	//     • Signature (HMAC)
	//     • Expiration time ("exp" claim)
	//     • Proper structure
	// -------------------------------------------------------------------------
	userId, err := utils.ValidateToken(token)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Invalid token",
		})
		return
	}

	// -------------------------------------------------------------------------
	// STEP 3 — Inject userId into Gin context
	//   This makes userId available to all route handlers, e.g.:
	//       userId := context.GetInt64("userId")
	// -------------------------------------------------------------------------
	context.Set("userId", userId)

	// -------------------------------------------------------------------------
	// STEP 4 — Allow request to continue
	//   If we don't call Next(), Gin stops processing here.
	// -------------------------------------------------------------------------
	context.Next()
}
