package handlers

import (
	"database/sql"
	"license-management-backend/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PackHandler struct {
	packRepo *models.SubscriptionPackRepository
}

func NewPackHandler(db *sql.DB) *PackHandler {
	return &PackHandler{
		packRepo: models.NewSubscriptionPackRepository(db),
	}
}

func (h *PackHandler) ListPacks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	packs, total, err := h.packRepo.List(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch subscription packs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"packs":   packs,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *PackHandler) GetPack(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("pack_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid pack ID"})
		return
	}

	pack, err := h.packRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch subscription pack"})
		return
	}

	if pack == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Subscription pack not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"pack":    pack,
	})
}

func (h *PackHandler) CreatePack(c *gin.Context) {
	var req struct {
		Name          string  `json:"name" binding:"required"`
		Description   string  `json:"description" binding:"required"`
		SKU           string  `json:"sku" binding:"required"`
		Price         float64 `json:"price" binding:"required,min=0"`
		ValidityMonths int    `json:"validity_months" binding:"required,min=1,max=12"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	pack, err := h.packRepo.Create(req.Name, req.Description, req.SKU, req.Price, req.ValidityMonths)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to create subscription pack"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"pack":    pack,
	})
}

func (h *PackHandler) UpdatePack(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("pack_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid pack ID"})
		return
	}

	var req struct {
		Name          string  `json:"name"`
		Description   string  `json:"description"`
		SKU           string  `json:"sku"`
		Price         float64 `json:"price"`
		ValidityMonths int    `json:"validity_months"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.packRepo.Update(id, req.Name, req.Description, req.SKU, req.Price, req.ValidityMonths); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to update subscription pack"})
		return
	}

	pack, _ := h.packRepo.FindByID(id)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"pack":    pack,
	})
}

func (h *PackHandler) DeletePack(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("pack_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid pack ID"})
		return
	}

	if err := h.packRepo.SoftDelete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to delete subscription pack"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Subscription pack deleted successfully",
	})
}


