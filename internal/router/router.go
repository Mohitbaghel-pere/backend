package router

import (
	"database/sql"
	"license-management-backend/internal/auth"
	"license-management-backend/internal/config"
	"license-management-backend/internal/handlers"
	"license-management-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB, cfg *config.Config) *gin.Engine {
	// Set JWT secret
	auth.SetJWTSecret(cfg.JWTSecret)

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-API-Key, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, cfg)
	customerHandler := handlers.NewCustomerHandler(db)
	packHandler := handlers.NewPackHandler(db)
	subscriptionHandler := handlers.NewSubscriptionHandler(db)
	dashboardHandler := handlers.NewDashboardHandler(db)

	// Public authentication endpoints
	api := r.Group("/api")
	{
		api.POST("/admin/login", authHandler.AdminLogin)
		api.POST("/customer/login", authHandler.CustomerLogin)
		api.POST("/customer/signup", authHandler.CustomerSignup)
	}

	// Protected frontend API endpoints
	v1 := r.Group("/api/v1")
	v1.Use(middleware.JWTAuthMiddleware(db))
	{
		// Admin routes
		admin := v1.Group("/admin")
		admin.Use(middleware.AdminOnlyMiddleware())
		{
			admin.GET("/dashboard", dashboardHandler.GetDashboard)
			admin.GET("/customers", customerHandler.ListCustomers)
			admin.POST("/customers", customerHandler.CreateCustomer)
			admin.GET("/customers/:customer_id", customerHandler.GetCustomer)
			admin.PUT("/customers/:customer_id", customerHandler.UpdateCustomer)
			admin.DELETE("/customers/:customer_id", customerHandler.DeleteCustomer)

			admin.GET("/subscription-packs", packHandler.ListPacks)
			admin.POST("/subscription-packs", packHandler.CreatePack)
			admin.PUT("/subscription-packs/:pack_id", packHandler.UpdatePack)
			admin.DELETE("/subscription-packs/:pack_id", packHandler.DeletePack)

			admin.GET("/subscriptions", subscriptionHandler.ListSubscriptions)
			admin.POST("/subscriptions/:subscription_id/approve", subscriptionHandler.ApproveSubscription)
			admin.POST("/customers/:customer_id/assign-subscription", subscriptionHandler.AssignSubscription)
			admin.DELETE("/customers/:customer_id/subscription/:subscription_id", subscriptionHandler.UnassignSubscription)
		}

		// Customer routes
		customer := v1.Group("/customer")
		customer.Use(middleware.CustomerOnlyMiddleware())
		{
			customer.GET("/subscription", subscriptionHandler.GetCurrentSubscription)
			customer.POST("/subscription", subscriptionHandler.RequestSubscription)
			customer.DELETE("/subscription", subscriptionHandler.DeactivateSubscription)
			customer.GET("/subscription-history", subscriptionHandler.GetSubscriptionHistory)
		}
	}

	// SDK endpoints
	sdk := r.Group("/sdk")
	{
		sdk.POST("/auth/login", authHandler.SDKLogin)

		sdkV1 := sdk.Group("/v1")
		sdkV1.Use(middleware.SDKAuthMiddleware(db))
		{
			sdkV1.GET("/subscription", subscriptionHandler.GetCurrentSubscription)
			sdkV1.POST("/subscription", subscriptionHandler.RequestSubscription)
			sdkV1.DELETE("/subscription", subscriptionHandler.DeactivateSubscription)
			sdkV1.GET("/subscription-history", subscriptionHandler.GetSubscriptionHistory)
		}
	}

	return r
}

