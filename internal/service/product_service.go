package service

import (
	"encoding/json"

	"github.com/TrungNguyen248/pixpaw-be/internal/dto"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/google/uuid"

	"github.com/gosimple/slug"
	"gorm.io/datatypes"
)

type ProductService interface {
	CreateProduct(req *CreateProductRequest) (*entity.Product, error)
	GetProducts(page, limit int, search string, categoryID uint) ([]entity.Product, int64, error)
	GetProductBySlug(slug string) (*entity.Product, error)
	GetProductsAdvanced(filter repository.ProductFilter) ([]dto.ProductListResponse, int64, error)
	UpdateProduct(id uuid.UUID, req *UpdateProductRequest) error
	DeleteProduct(id uuid.UUID) error
	GetProductById(id uuid.UUID) (*entity.Product, error)

	UpdateVariant(id uuid.UUID, req *UpdateVariantRequest) error
	DeleteVariant(id uuid.UUID) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

// --- DTOs ---

type VariantDTO struct {
	SkuCode        string  `json:"sku_code" binding:"required"`
	Size           string  `json:"size"`
	Color          string  `json:"color"`
	StockQuantity  int     `json:"stock_quantity"`
	PriceAdjustment float64 `json:"price_adjustment"`
}

type CreateProductRequest struct {
	CategoryID     uint         `json:"category_id" binding:"required"`
	Name           string       `json:"name" binding:"required"`
	Description    string       `json:"description"`
	BasePrice      float64      `json:"base_price" binding:"required"`
	Images         []string     `json:"images"` // Mảng string URL
	IsCustomizable bool         `json:"is_customizable"`
	Variants       []VariantDTO `json:"variants"`
}

type UpdateProductRequest struct {
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	BasePrice      float64        `json:"base_price"`
	Images         []string       `json:"images"`
	IsCustomizable *bool          `json:"is_customizable"`
	IsActive       *bool          `json:"is_active"`
	IsBestSeller   *bool          `json:"is_best_seller"`
	IsNew          *bool          `json:"is_new"`
	CategoryID     uint           `json:"category_id"`
}

type UpdateVariantRequest struct {
	SkuCode         string  `json:"sku_code"`
	Size            string  `json:"size"`
	Color           string  `json:"color"`
	StockQuantity   *int    `json:"stock_quantity"`   // Pointer để cho phép set về 0
	PriceAdjustment *float64 `json:"price_adjustment"`
}

// --- Implementation ---

func (s *productService) CreateProduct(req *CreateProductRequest) (*entity.Product, error) {
	// 1. Convert mảng string -> JSONB của GORM
	imgJSON, _ := json.Marshal(req.Images)

	// 2. Map DTO -> Entity Product
	product := &entity.Product{
		CategoryID:     req.CategoryID,
		Name:           req.Name,
		Slug:           slug.Make(req.Name),
		Description:    req.Description,
		BasePrice:      req.BasePrice,
		Images:         datatypes.JSON(imgJSON),
		IsCustomizable: req.IsCustomizable,
		IsActive:       true,
	}

	// 3. Map DTO -> Entity Variants
	for _, v := range req.Variants {
		product.Variants = append(product.Variants, entity.ProductVariant{
			SkuCode:        v.SkuCode,
			Size:           v.Size,
			Color:          v.Color,
			StockQuantity:  v.StockQuantity,
			PriceAdjustment: v.PriceAdjustment,
		})
	}

	// 4. Gọi Repo lưu vào DB
	err := s.repo.Create(product)
	return product, err
}

func (s *productService) GetProducts(page, limit int, search string, categoryID uint) ([]entity.Product, int64, error) {
	if page <= 0 { page = 1 }
	if limit <= 0 { limit = 10 }
	return s.repo.FindAll(page, limit, search, categoryID)
}

func (s *productService) GetProductBySlug(slug string) (*entity.Product, error) {
    return s.repo.FindBySlug(slug)
}

func (s *productService) GetProductById(id uuid.UUID) (*entity.Product, error) {
    return s.repo.FindByID(id)
}

func (s *productService) GetProductsAdvanced(f repository.ProductFilter) ([]dto.ProductListResponse, int64, error) {
	if f.Page <= 0 { f.Page = 1 }
	if f.Limit <= 0 { f.Limit = 10 }
	return s.repo.FindAllAdvanced(f)
}

func (s *productService) UpdateProduct(id uuid.UUID, req *UpdateProductRequest) error {
	// 1. Tìm sản phẩm cũ
	product, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// 2. Map dữ liệu mới (chỉ update những trường gửi lên)
	if req.Name != "" { product.Name = req.Name }
	if req.Description != "" { product.Description = req.Description }
	if req.BasePrice > 0 { product.BasePrice = req.BasePrice }
	if req.CategoryID != 0 { product.CategoryID = req.CategoryID }
    if len(req.Images) > 0 {
        imgJSON, _ := json.Marshal(req.Images)
        product.Images = datatypes.JSON(imgJSON)
    }
    
    // Pointer check
	if req.IsCustomizable != nil { product.IsCustomizable = *req.IsCustomizable }
	if req.IsActive != nil { product.IsActive = *req.IsActive }
	if req.IsBestSeller != nil { product.IsBestSeller = *req.IsBestSeller }
	if req.IsNew != nil { product.IsNew = *req.IsNew }

	return s.repo.Update(product)
}

func (s *productService) DeleteProduct(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *productService) UpdateVariant(id uuid.UUID, req *UpdateVariantRequest) error {
	v, err := s.repo.GetVariantByID(id)
	if err != nil { return err }

	if req.SkuCode != "" { v.SkuCode = req.SkuCode }
	if req.Size != "" { v.Size = req.Size }
	if req.Color != "" { v.Color = req.Color }
	if req.StockQuantity != nil { v.StockQuantity = *req.StockQuantity }
	if req.PriceAdjustment != nil { v.PriceAdjustment = *req.PriceAdjustment }

	return s.repo.UpdateVariant(v)
}

func (s *productService) DeleteVariant(id uuid.UUID) error {
	return s.repo.DeleteVariant(id)
}