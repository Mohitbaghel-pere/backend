package handlers

import (
	"database/sql"
	"license-management-backend/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	db               *sql.DB
	customerRepo     *models.CustomerRepository
	subscriptionRepo *models.SubscriptionRepository
}

func NewDashboardHandler(db *sql.DB) *DashboardHandler {
	return &DashboardHandler{
		db:               db,
		customerRepo:     models.NewCustomerRepository(db),
		subscriptionRepo: models.NewSubscriptionRepository(db),
	}
}

func (h *DashboardHandler) GetDashboard(c *gin.Context) {
	// Get total customers
	var totalCustomers int
	err := h.db.QueryRow(`SELECT COUNT(*) FROM customers WHERE deleted_at IS NULL`).Scan(&totalCustomers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch dashboard data"})
		return
	}

	// Get active subscriptions
	activeSubs, _, _ := h.subscriptionRepo.List(1, 1000, "active")
	activeCount := len(activeSubs)

	// Get pending requests
	pendingSubs, _, _ := h.subscriptionRepo.List(1, 1000, "requested")
	pendingCount := len(pendingSubs)

	// Calculate total revenue (simplified - sum of all active subscription prices)
	var totalRevenue float64
	for _, sub := range activeSubs {
		totalRevenue += sub.Price
	}

	// Get recent activities (last 10 subscriptions)
	recentSubs, _, _ := h.subscriptionRepo.List(1, 10, "")
	activities := make([]gin.H, 0)
	for _, sub := range recentSubs {
		activityType := "subscription_" + sub.Status
		activities = append(activities, gin.H{
			"type":      activityType,
			"pack":      sub.PackName,
			"timestamp": sub.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"total_customers":      totalCustomers,
			"active_subscriptions": activeCount,
			"pending_requests":     pendingCount,
			"total_revenue":        totalRevenue,
			"recent_activities":    activities,
		},
	})
}
