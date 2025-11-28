package handlers

import (
	"database/sql"
	"license-management-backend/internal/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type SubscriptionHandler struct {
	subscriptionRepo *models.SubscriptionRepository
	packRepo         *models.SubscriptionPackRepository
	customerRepo     *models.CustomerRepository
}

func NewSubscriptionHandler(db *sql.DB) *SubscriptionHandler {
	return &SubscriptionHandler{
		subscriptionRepo: models.NewSubscriptionRepository(db),
		packRepo:         models.NewSubscriptionPackRepository(db),
		customerRepo:     models.NewCustomerRepository(db),
	}
}

func (h *SubscriptionHandler) GetCurrentSubscription(c *gin.Context) {
	customerID, exists := c.Get("customer_id")
	if !exists {
		userID, _ := c.Get("user_id")
		customer, err := h.customerRepo.FindByUserID(userID.(int))
		if err != nil || customer == nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Customer not found"})
			return
		}
		customerID = customer.ID
	}

	subscription, err := h.subscriptionRepo.FindActiveByCustomerID(customerID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch subscription"})
		return
	}

	if subscription == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "No active subscription found"})
		return
	}

	isValid := subscription.Status == "active" && (subscription.ExpiresAt == nil || subscription.ExpiresAt.After(time.Now()))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"subscription": gin.H{
			"id":              subscription.ID,
			"pack":            gin.H{"name": subscription.PackName, "sku": subscription.PackSKU, "price": subscription.Price, "validity_months": subscription.ValidityMonths},
			"status":          subscription.Status,
			"assigned_at":    subscription.AssignedAt,
			"expires_at":     subscription.ExpiresAt,
			"is_valid":       isValid,
		},
	})
}

func (h *SubscriptionHandler) RequestSubscription(c *gin.Context) {
	var req struct {
		SKU    string `json:"sku"`
		PackSKU string `json:"pack_sku"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	// Support both sku and pack_sku fields
	sku := req.SKU
	if sku == "" {
		sku = req.PackSKU
	}
	if sku == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "sku or pack_sku is required"})
		return
	}

	pack, err := h.packRepo.FindBySKU(sku)
	if err != nil || pack == nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid subscription pack SKU"})
		return
	}

	customerID, exists := c.Get("customer_id")
	if !exists {
		userID, _ := c.Get("user_id")
		customer, err := h.customerRepo.FindByUserID(userID.(int))
		if err != nil || customer == nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Customer not found"})
			return
		}
		customerID = customer.ID
	}

	// Check for active subscription
	activeSub, _ := h.subscriptionRepo.FindActiveByCustomerID(customerID.(int))
	if activeSub != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Customer already has an active subscription"})
		return
	}

	subscription, err := h.subscriptionRepo.Create(customerID.(int), pack.ID, "requested")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to create subscription request"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Subscription request submitted successfully",
		"subscription": gin.H{
			"id":           subscription.ID,
			"status":       subscription.Status,
			"requested_at": subscription.RequestedAt,
		},
	})
}

func (h *SubscriptionHandler) DeactivateSubscription(c *gin.Context) {
	customerID, exists := c.Get("customer_id")
	if !exists {
		userID, _ := c.Get("user_id")
		customer, err := h.customerRepo.FindByUserID(userID.(int))
		if err != nil || customer == nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Customer not found"})
			return
		}
		customerID = customer.ID
	}

	subscription, err := h.subscriptionRepo.FindActiveByCustomerID(customerID.(int))
	if err != nil || subscription == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "No active subscription found"})
		return
	}

	if err := h.subscriptionRepo.Deactivate(subscription.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to deactivate subscription"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"message":       "Subscription deactivated successfully",
		"deactivated_at": time.Now(),
	})
}

func (h *SubscriptionHandler) GetSubscriptionHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	sort := c.DefaultQuery("sort", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	customerID, exists := c.Get("customer_id")
	if !exists {
		userID, _ := c.Get("user_id")
		customer, err := h.customerRepo.FindByUserID(userID.(int))
		if err != nil || customer == nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Customer not found"})
			return
		}
		customerID = customer.ID
	}

	subscriptions, total, err := h.subscriptionRepo.FindByCustomerID(customerID.(int), page, limit, sort)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch subscription history"})
		return
	}

	history := make([]gin.H, 0)
	for _, sub := range subscriptions {
		history = append(history, gin.H{
			"id":          sub.ID,
			"pack_name":   sub.PackName,
			"status":      sub.Status,
			"assigned_at": sub.AssignedAt,
			"expires_at":  sub.ExpiresAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"history": history,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *SubscriptionHandler) ListSubscriptions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	subscriptions, total, err := h.subscriptionRepo.List(page, limit, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch subscriptions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"subscriptions": subscriptions,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *SubscriptionHandler) ApproveSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("subscription_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid subscription ID"})
		return
	}

	if err := h.subscriptionRepo.Approve(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to approve subscription"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Subscription approved successfully",
	})
}

func (h *SubscriptionHandler) AssignSubscription(c *gin.Context) {
	customerID, err := strconv.Atoi(c.Param("customer_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid customer ID"})
		return
	}

	var req struct {
		PackID int `json:"pack_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	pack, err := h.packRepo.FindByID(req.PackID)
	if err != nil || pack == nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid subscription pack"})
		return
	}

	// Check for active subscription
	activeSub, _ := h.subscriptionRepo.FindActiveByCustomerID(customerID)
	if activeSub != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Customer already has an active subscription"})
		return
	}

	// Create and activate subscription
	subscription, err := h.subscriptionRepo.Create(customerID, pack.ID, "active")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to assign subscription"})
		return
	}

	expiresAt := time.Now().AddDate(0, pack.ValidityMonths, 0)
	if err := h.subscriptionRepo.Activate(subscription.ID, expiresAt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to activate subscription"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Subscription assigned successfully",
	})
}

func (h *SubscriptionHandler) UnassignSubscription(c *gin.Context) {
	subscriptionID, err := strconv.Atoi(c.Param("subscription_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid subscription ID"})
		return
	}

	if err := h.subscriptionRepo.Deactivate(subscriptionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to unassign subscription"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Subscription unassigned successfully",
	})
}


