// Package app wires up the Gin router with all routes and middleware.
package app

import (
	"github.com/gin-gonic/gin"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/handler"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/middleware"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/pkg/token"
	"github.com/mellonx/local/gin-tdd-scaffold/internal/service"
)

// SetupRouter configures routes and returns the Gin engine.
func SetupRouter(authSvc *service.AuthService, tokens *token.Manager) *gin.Engine {
	r := gin.Default()

	authHandler := handler.NewAuthHandler(authSvc)

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected route example — any endpoint under /me requires a valid token
		me := v1.Group("/me")
		me.Use(middleware.Auth(tokens))
		{
			me.GET("", func(c *gin.Context) {
				uid := c.GetUint(middleware.ContextUserID)
				c.JSON(200, gin.H{"user_id": uid, "message": "authenticated"})
			})
		}
	}

	return r
}
