package handler

import (
	"net/http"

	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CartHandler struct {
	service service.CartService
}

func NewCartHandler(service service.CartService) *CartHandler {
	return &CartHandler{service: service}
}

// GET /api/v1/cart
func (h *CartHandler) GetCart(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	
	cart, err := h.service.GetCart(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi lấy giỏ hàng", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Thành công", cart)
}

// POST /api/v1/cart/add
func (h *CartHandler) AddToCart(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	var req service.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
		return
	}

	if err := h.service.AddToCart(userID, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "Thêm thất bại", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Đã thêm vào giỏ", nil)
}

// PUT /api/v1/cart/items/:id
func (h *CartHandler) UpdateItem(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	itemID, _ := uuid.Parse(c.Param("id"))
	
	type Req struct {
		Quantity int `json:"quantity"`
	}
	var req Req
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Lỗi", err.Error())
		return
	}

	if err := h.service.UpdateItem(userID, itemID, req.Quantity); err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi cập nhật", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Cập nhật thành công", nil)
}

// DELETE /api/v1/cart/items/:id
func (h *CartHandler) RemoveItem(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)
	itemID, _ := uuid.Parse(c.Param("id"))

	if err := h.service.RemoveItem(userID, itemID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi xóa", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Đã xóa sản phẩm", nil)
}