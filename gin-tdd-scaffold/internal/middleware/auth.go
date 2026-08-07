// Package middleware holds Gin middleware.
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/response"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/token"
)

// ContextUserID is the gin.Context key holding the authenticated user id.
const ContextUserID = "userID"

// Auth returns middleware that validates the Bearer JWT and stores the user id
// in the request context. Requests without a valid token are rejected with 401.
func Auth(tokens *token.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Error(c, http.StatusUnauthorized, "missing or malformed authorization header")
			c.Abort()
			return
		}

		claims, err := tokens.Parse(parts[1])
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid or expired token")
			c.Abort()
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Next()
	}
}
