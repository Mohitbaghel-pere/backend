package middleware

import (
	"database/sql"
	"license-management-backend/internal/auth"
	"license-management-backend/internal/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuthMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Authorization header required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid authorization header format"})
			c.Abort()
			return
		}

		claims, err := auth.ValidateJWT(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid or expired token"})
			c.Abort()
			return
		}

		userID := int(claims["user_id"].(float64))
		role := claims["role"].(string)

		c.Set("user_id", userID)
		c.Set("role", role)
		c.Set("email", claims["email"])

		c.Next()
	}
}

func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func CustomerOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "customer" {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Customer access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func SDKAuthMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "X-API-Key header required"})
			c.Abort()
			return
		}

		userRepo := models.NewUserRepository(db)
		user, err := userRepo.FindByAPIKey(apiKey)
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid API key"})
			c.Abort()
			return
		}

		if user.Role != "customer" {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "API key must belong to a customer"})
			c.Abort()
			return
		}

		// Get customer
		customerRepo := models.NewCustomerRepository(db)
		customer, err := customerRepo.FindByUserID(user.ID)
		if err != nil || customer == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Customer not found"})
			c.Abort()
			return
		}

		c.Set("user_id", user.ID)
		c.Set("customer_id", customer.ID)
		c.Set("role", user.Role)
		c.Set("email", user.Email)

		c.Next()
	}
}


