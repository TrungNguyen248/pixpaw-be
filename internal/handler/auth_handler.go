package handler

import (
	"net/http"
	"strconv"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"
	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	// Validate JSON đầu vào
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu đầu vào không hợp lệ", err.Error())
		return
	}

	token, err := h.authService.Register(&req)
	if err != nil {
		response.Error(c, http.StatusConflict, err.Error(), err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Đăng ký thành công", gin.H{
		"token":   token,
	})
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu đầu vào không hợp lệ", err.Error())
		return
	}

	token, err := h.authService.Login(&req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error(), err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Đăng nhập thành công", gin.H{
		"token": token,
	})
}

//admin
// GET /api/v1/admin/users
func (h *AuthHandler) AdminGetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	keyword := c.Query("keyword")

	result, err := h.authService.GetUsers(page, limit, keyword)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi lấy danh sách user", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Thành công", result)
}

// GET /api/v1/admin/users/:id
func (h *AuthHandler) AdminGetUserDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID không hợp lệ", err.Error())
		return
	}

	user, err := h.authService.GetUserDetail(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Không tìm thấy user", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Thành công", user)
}

// POST /api/v1/admin/users/:id
// Body: { "status": "disabled" } hoặc { "status": "active" }
func (h *AuthHandler) AdminUpdateStatusUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID không hợp lệ", err.Error())
		return
	}

	// Nhận status từ body để linh hoạt (block hoặc unblock)
	type BlockReq struct {
		Status string `json:"status"` // "active" hoặc "disabled"
	}
	var req BlockReq
	if err := c.ShouldBindJSON(&req); err != nil {
		// Nếu không gửi body, mặc định là BLOCK (disabled)
		req.Status = entity.UserStatusDisabled
	}

	err = h.authService.UpdateUserStatus(id, req.Status)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Cập nhật thất bại", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Cập nhật trạng thái thành công", gin.H{
		"id":     id,
		"status": req.Status,
	})
}