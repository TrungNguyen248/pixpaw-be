package handler

import (
	"net/http"
	"strconv"

	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"
	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	service service.CategoryService
}

func NewCategoryHandler(service service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// POST /api/v1/categories
func (h *CategoryHandler) Create(c *gin.Context) {
	var req service.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu không hợp lệ", err.Error())
		return
	}

	cat, err := h.service.CreateCategory(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi tạo danh mục", err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Tạo danh mục thành công", cat)
}

// GET /api/v1/categories
func (h *CategoryHandler) GetAll(c *gin.Context) {
	cats, err := h.service.GetAllCategories()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi lấy danh sách", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Thành công", cats)
}

// PUT /api/v1/categories/:id
func (h *CategoryHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var req service.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu không hợp lệ", err.Error())
		return
	}

	if err := h.service.UpdateCategory(uint(id), &req); err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi cập nhật", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Cập nhật thành công", nil)
}

// DELETE /api/v1/categories/:id
func (h *CategoryHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	if err := h.service.DeleteCategory(uint(id)); err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi xóa danh mục", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Xóa thành công", nil)
}