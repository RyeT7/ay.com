package router

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/gin-gonic/gin"
)

func (r *Router) UserAuthorized(ctx context.Context) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			log.Print(authHeader)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
			c.Abort()
			return
		}

		reqAcc := &auth.AccessTokenToUserRequest{
			AccessToken: parts[1],
		}

		respAcc, err := r.authHandler.AccessTokenToUser(context.Background(), reqAcc)
		if err != nil {
			log.Printf("Error getting user from token: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
			c.Abort()
			return
		}

		c.Set(entities.CTX_USER_KEY, respAcc.UserId)

		c.Next()
	}
}

func (r *Router) AdminAuthorized(ctx context.Context) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			log.Print(authHeader)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
			c.Abort()
			return
		}

		reqAcc := &auth.AccessTokenToUserRequest{
			AccessToken: parts[1],
		}

		respAcc, err := r.authHandler.AccessTokenToUser(context.Background(), reqAcc)
		if err != nil {
			log.Printf("Error getting user from token: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
			c.Abort()
			return
		}

		// Debug logging
		log.Printf("AdminAuthorized - UserID: %s, UserRole: %s", respAcc.UserId, respAcc.UserRole)

		if respAcc.UserRole != "admin" {
			log.Printf("Access denied - UserRole: %s, Expected: admin", respAcc.UserRole)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
			c.Abort()
			return
		}

		c.Set(entities.CTX_USER_KEY, respAcc.UserId)

		c.Next()
	}
}
