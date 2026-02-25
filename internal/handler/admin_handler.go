package handler

import (
	"net/http"

	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	service service.AdminService
}

func NewAdminHandler(service service.AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

// GET /api/v1/admin/stats/dashboard
func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	stats, err := h.service.GetDashboardStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats", "details": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

// GET /api/v1/admin/stats/revenue
func (h *AdminHandler) GetRevenueChart(c *gin.Context) {
	chart, err := h.service.GetRevenueChart()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chart data", "details": err.Error()})
		return
	}
	c.JSON(http.StatusOK, chart)
}