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
	"strings"

	"example.com/rest-api/utils"
	"github.com/gin-gonic/gin"
)

func Authenticate(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Missing token"})
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid token format"})
		return
	}

	token := parts[1]

	userId, err := utils.ValidateToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid token"})
		return
	}

	c.Set("userId", userId)
	c.Next()
}
