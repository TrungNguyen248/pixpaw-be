package handler

import (
	"net/http"

	"github.com/TrungNguyen248/pixpaw-be/internal/dto"
	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"
	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type VoucherHandler struct {
	service service.VoucherService
}

func NewVoucherHandler(s service.VoucherService) *VoucherHandler {
	return &VoucherHandler{service: s}
}

// POST /api/v1/vouchers/apply (Kiểm tra mã xem được giảm bao nhiêu)
func (h *VoucherHandler) Apply(c *gin.Context) {
	type ApplyReq struct {
		Code       string  `json:"code" binding:"required"`
		OrderTotal float64 `json:"order_total" binding:"required"`
	}
	var req ApplyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
		return
	}

	// Lấy UserID nếu có (để check lịch sử dùng)
	var userIDPtr *uuid.UUID
	if val, exists := c.Get("userID"); exists {
		uid := val.(uuid.UUID)
		userIDPtr = &uid
	}

	amount, voucher, err := h.service.CalculateDiscount(req.Code, req.OrderTotal, userIDPtr, "")
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Áp dụng mã thành công", gin.H{
		"discount_amount": amount,
		"voucher_code":    voucher.Code,
		"voucher_id":      voucher.ID,
		"final_total":     req.OrderTotal - amount,
	})
}

//admin
// POST /api/v1/vouchers 
func (h *VoucherHandler) Create(c *gin.Context) {
	var req service.CreateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
		return
	}

	v, err := h.service.CreateVoucher(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi tạo voucher", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Tạo thành công", v)
}

// GET /api/v1/admin/vouchers
func (h *VoucherHandler) GetAll(c *gin.Context) {
	vouchers, err := h.service.GetAllVouchers()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi lấy danh sách voucher", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Thành công", vouchers)
}

// DELETE /api/v1/admin/vouchers/:id
func (h *VoucherHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID không hợp lệ", err.Error())
		return
	}

	if err := h.service.DeleteVoucher(id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Xóa thất bại", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Xóa voucher thành công", nil)
}

// PUT /api/v1/admin/vouchers/:id
func (h *VoucherHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID không hợp lệ", err.Error())
		return
	}

	var req dto.UpdateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
		return
	}

	v, err := h.service.UpdateVoucher(id, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Cập nhật thất bại", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Cập nhật thành công", v)
}