package handler

import (
	"net/http"
	"strconv"

	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OrderHandler struct {
	service service.OrderService
}

func NewOrderHandler(service service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

// POST /api/v1/orders
func (h *OrderHandler) Create(c *gin.Context) {
	var userIDPtr *uuid.UUID

	// 1. Kiểm tra xem có UserID trong context không (Do Middleware nhét vào)
	if val, exists := c.Get("userID"); exists {
		// Ép kiểu về UUID rồi lấy địa chỉ (pointer)
		uid := val.(uuid.UUID)
		userIDPtr = &uid
	} else {
		userIDPtr = nil // Guest
	}

	// 2. Parse Body
	var req service.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu không hợp lệ", err.Error())
		return
	}

	// 3. Gọi Service
	order, err := h.service.CreateOrder(userIDPtr, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Đặt hàng thất bại", err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Đặt hàng thành công", order)
}

// GET /api/v1/orders/my-orders
func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID) // Dùng MustGet cho nhanh vì đã qua Auth Middleware

	orders, err := h.service.GetMyOrders(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi lấy đơn hàng", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Thành công", orders)
}

// PUT /api/v1/orders/:id/status
func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := uuid.Parse(idStr)

	type Req struct {
		Status string `json:"status" binding:"required"`
	}
	var req Req
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
		return
	}

	err := h.service.UpdateOrderStatus(id, req.Status)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Cập nhật thất bại", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Cập nhật trạng thái thành công", nil)
}

//admin
// GET /api/v1/admin/orders
func (h *OrderHandler) AdminGetOrders(c *gin.Context) {
	// 1. Lấy Query Params
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	status := c.Query("status")   // Optional: PENDING, COMPLETED...
	keyword := c.Query("keyword") // Optional: Search theo ID hoặc SĐT

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	// 2. Gọi Service
	result, err := h.service.GetOrdersForAdmin(page, limit, status, keyword)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi lấy danh sách đơn hàng", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Lấy danh sách thành công", result)
}

// GET /api/v1/admin/orders/:id
func (h *OrderHandler) AdminGetDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID đơn hàng không hợp lệ", err.Error())
		return
	}

	order, err := h.service.GetOrderDetail(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Không tìm thấy đơn hàng", err.Error())
		return
	}

	// Entity Order đã chứa Items -> CustomDesignData (JSON) & CustomPreviewImage
	// Nên FE Admin có thể đọc trực tiếp các field này để hiển thị ảnh và tải file in.
	response.Success(c, http.StatusOK, "Lấy chi tiết thành công", order)
}