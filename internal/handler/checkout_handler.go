package handler

import (
	"net/http"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CheckoutHandler struct {
	service service.CheckoutService
}

func NewCheckoutHandler(service service.CheckoutService) *CheckoutHandler {
	return &CheckoutHandler{service: service}
}

func (h *CheckoutHandler) InitSession(c *gin.Context) {
	var req struct {
		Items []entity.CheckoutItemReq `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

    // Lấy userID từ token (nếu có)
    userID := c.MustGet("userID").(uuid.UUID) // Implement logic lấy từ context middleware
	

	sessionID, err := h.service.InitSession(c.Request.Context(), userID, req.Items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"session_id": sessionID})
}

func (h *CheckoutHandler) GetSession(c *gin.Context) {
	sessionID := c.Param("id")
	session, err := h.service.GetSession(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session expired"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": session})
}