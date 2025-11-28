package handlers

import (
	"database/sql"
	"license-management-backend/internal/auth"
	"license-management-backend/internal/config"
	"license-management-backend/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userRepo     *models.UserRepository
	customerRepo *models.CustomerRepository
	config       *config.Config
}

func NewAuthHandler(db *sql.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		userRepo:     models.NewUserRepository(db),
		customerRepo: models.NewCustomerRepository(db),
		config:       cfg,
	}
}

func (h *AuthHandler) AdminLogin(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	user, err := h.userRepo.FindByEmail(req.Email)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	if user.Role != "admin" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	token, err := auth.GenerateJWT(user.ID, user.Email, user.Role, h.config.JWTExpiration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"token":      token,
		"email":      user.Email,
		"expires_in": h.config.JWTExpiration * 3600,
	})
}

func (h *AuthHandler) CustomerLogin(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	user, err := h.userRepo.FindByEmail(req.Email)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	if user.Role != "customer" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	customer, err := h.customerRepo.FindByUserID(user.ID)
	if err != nil || customer == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Customer profile not found"})
		return
	}

	token, err := auth.GenerateJWT(user.ID, user.Email, user.Role, h.config.JWTExpiration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"token":      token,
		"name":       customer.Name,
		"phone":      customer.Phone,
		"expires_in": h.config.JWTExpiration * 3600,
	})
}

func (h *AuthHandler) CustomerSignup(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Phone    string `json:"phone" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	// Check if user already exists
	existingUser, _ := h.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Email already registered"})
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to process password"})
		return
	}

	// Create user
	user, err := h.userRepo.Create(req.Email, passwordHash, "customer")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to create user"})
		return
	}

	// Create customer
	customer, err := h.customerRepo.Create(user.ID, req.Name, req.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to create customer profile"})
		return
	}

	// Generate token
	token, err := auth.GenerateJWT(user.ID, user.Email, user.Role, h.config.JWTExpiration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success":    true,
		"message":    "Account created successfully",
		"token":      token,
		"name":       customer.Name,
		"phone":      customer.Phone,
		"expires_in": h.config.JWTExpiration * 3600,
	})
}

func (h *AuthHandler) SDKLogin(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	user, err := h.userRepo.FindByEmail(req.Email)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	if user.Role != "customer" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
		return
	}

	customer, err := h.customerRepo.FindByUserID(user.ID)
	if err != nil || customer == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Customer profile not found"})
		return
	}

	// Generate or get existing API key
	var apiKey string
	if user.APIKey != nil && *user.APIKey != "" {
		apiKey = *user.APIKey
	} else {
		apiKey, err = auth.GenerateAPIKey()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate API key"})
			return
		}
		if err := h.userRepo.UpdateAPIKey(user.ID, apiKey); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to save API key"})
			return
		}
	}

	// Optional: Generate JWT token as well
	token, _ := auth.GenerateJWT(user.ID, user.Email, user.Role, h.config.JWTExpiration)

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"api_key":    apiKey,
		"token":      token,
		"name":       customer.Name,
		"phone":      customer.Phone,
		"expires_in": h.config.JWTExpiration * 3600,
	})
}


