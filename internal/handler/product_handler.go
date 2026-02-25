package handler

import (
	"net/http"

	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"
	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service service.ProductService
}

func NewProductHandler(service service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// POST /api/v1/products
func (h *ProductHandler) Create(c *gin.Context) {
	var req service.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu không hợp lệ", err.Error())
		return
	}

	product, err := h.service.CreateProduct(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi tạo sản phẩm", err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Tạo sản phẩm thành công", product)
}

// GET /api/v1/products?page=1&limit=10&search=ao&category_id=1
func (h *ProductHandler) GetAll(c *gin.Context) {
	var filter repository.ProductFilter
	// BindQuery sẽ tự map ?min_price=100&sort=newest vào struct
	if err := c.ShouldBindQuery(&filter); err != nil {
		response.Error(c, http.StatusBadRequest, "Lỗi tham số lọc", err.Error())
		return
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	products, total, err := h.service.GetProductsAdvanced(filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Lỗi server", err.Error())
		return
	}

	response.SuccessPaging(c, products, filter.Page, filter.Limit, total)
}

// PUT /api/v1/products/:id
func (h *ProductHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
		return
	}

	if err := h.service.UpdateProduct(id, &req); err != nil {
		response.Error(c, http.StatusInternalServerError, "Update thất bại", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Cập nhật sản phẩm thành công", nil)
}

// DELETE /api/v1/products/:id
func (h *ProductHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.service.DeleteProduct(id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Xóa thất bại", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Xóa sản phẩm thành công", nil)
}

// PUT /api/v1/products/variants/:id
func (h *ProductHandler) UpdateVariant(c *gin.Context) {
    id, _ := uuid.Parse(c.Param("id"))
    var req service.UpdateVariantRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Error(c, http.StatusBadRequest, "Dữ liệu lỗi", err.Error())
        return
    }
    
    if err := h.service.UpdateVariant(id, &req); err != nil {
        response.Error(c, http.StatusInternalServerError, "Update variant thất bại", err.Error())
        return
    }
    response.Success(c, http.StatusOK, "Cập nhật biến thể thành công", nil)
}

// DELETE /api/v1/products/variants/:id
func (h *ProductHandler) DeleteVariant(c *gin.Context) {
    id, _ := uuid.Parse(c.Param("id"))
    if err := h.service.DeleteVariant(id); err != nil {
        response.Error(c, http.StatusInternalServerError, "Xóa variant thất bại", err.Error())
        return
    }
    response.Success(c, http.StatusOK, "Xóa biến thể thành công", nil)
}

// GET /api/v1/products/:slug
func (h *ProductHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	
	product, err := h.service.GetProductBySlug(slug)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Sản phẩm không tồn tại", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Lấy sản phẩm thành công", product)
}

func (h *ProductHandler) GetById(c *gin.Context) {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)

	if err != nil {
		response.Error(c, http.StatusBadRequest, "Lỗi dữ liệu", err.Error())
	}

	product, err := h.service.GetProductById(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Sản phẩm không tồn tại", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Lấy sản phẩm thành công", product)
}