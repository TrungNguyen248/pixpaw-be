package repository

import (
	"strings"

	"github.com/TrungNguyen248/pixpaw-be/internal/dto"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type ProductFilter struct {
	Page     int     `form:"page"`
	Limit    int     `form:"limit"`
	Search   string  `form:"search"`
	
	CategoryID uint   `form:"category_id"`
	
	// Lọc giá
	MinPrice float64 `form:"min_price"`
	MaxPrice float64 `form:"max_price"`
	
	// Lọc thuộc tính
	Color        string `form:"color"`
	IsBestSeller *bool  `form:"is_best_seller"` // Dùng pointer để phân biệt true/false/nil
	IsNew        *bool  `form:"is_new"`

	// Sắp xếp: price_asc, price_desc, newest, best_selling
	Sort string `form:"sort"`
}



type ProductRepository interface {
	Create(product *entity.Product) error
	FindAll(page, limit int, search string, categoryID uint) ([]entity.Product, int64, error)
	FindBySlug(slug string) (*entity.Product, error)
	FindByID(id uuid.UUID) (*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id uuid.UUID) error

	FindAllAdvanced(filter ProductFilter) ([]dto.ProductListResponse, int64, error)
    
    // Variant
	UpdateVariant(variant *entity.ProductVariant) error
	DeleteVariant(id uuid.UUID) error
	GetVariantByID(id uuid.UUID) (*entity.ProductVariant, error)
}

type productRepo struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db: db}
}

func (r *productRepo) Create(product *entity.Product) error {
	// GORM đủ thông minh để tự insert cả Variants đi kèm
	return r.db.Create(product).Error
}

func (r *productRepo) FindAll(page, limit int, search string, categoryID uint) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64
	
	offset := (page - 1) * limit
	query := r.db.Model(&entity.Product{}).Preload("Category").Preload("Variants")

	// 1. Filter theo tên (Search)
	if search != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(search)+"%")
	}

	// 2. Filter theo danh mục
	if categoryID != 0 {
		query = query.Where("category_id = ?", categoryID)
	}

	// 3. Đếm tổng số bản ghi (để làm phân trang)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 4. Lấy dữ liệu phân trang
	err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&products).Error
	return products, total, err
}

func (r *productRepo) FindAllAdvanced(f ProductFilter) ([]dto.ProductListResponse, int64, error) {
    // 1. Sử dụng Entity để query (An toàn nhất với GORM)
    var entities []entity.Product
    var total int64

    // Khởi tạo query
    // Preload Category để lấy tên danh mục
    // KHÔNG Preload Variants ở đây để tối ưu tốc độ
    query := r.db.Model(&entity.Product{}).Preload("Category")

    // --- CÁC BỘ LỌC CƠ BẢN ---
    if f.Search != "" {
        searchKeyword := "%" + strings.ToLower(f.Search) + "%"
        query = query.Where("LOWER(products.name) LIKE ? OR products.slug LIKE ?", searchKeyword, searchKeyword)
    }
    if f.CategoryID != 0 {
        query = query.Where("products.category_id = ?", f.CategoryID)
    }
    if f.MinPrice > 0 {
        query = query.Where("products.base_price >= ?", f.MinPrice)
    }
    if f.MaxPrice > 0 {
        query = query.Where("products.base_price <= ?", f.MaxPrice)
    }
    if f.IsBestSeller != nil {
        query = query.Where("products.is_best_seller = ?", *f.IsBestSeller)
    }
    if f.IsNew != nil {
        query = query.Where("products.is_new = ?", *f.IsNew)
    }

    // --- BỘ LỌC MÀU SẮC (SỬA LẠI) ---
    // Thay vì Join + Group (gây lỗi SQL), ta dùng Subquery:
    // "Tìm sản phẩm có ID nằm trong danh sách các ID có biến thể màu X"
    if f.Color != "" {
        // SELECT product_id FROM product_variants WHERE color = 'Trắng'
        subQuery := r.db.Model(&entity.ProductVariant{}).
            Select("product_id").
            Where("LOWER(color) = ?", strings.ToLower(f.Color))
        
        query = query.Where("products.id IN (?)", subQuery)
    }

    // --- ĐẾM TỔNG SỐ (Trước khi phân trang) ---
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // --- SORTING ---
    switch f.Sort {
    case "price_asc":
        query = query.Order("products.base_price ASC")
    case "price_desc":
        query = query.Order("products.base_price DESC")
    case "newest":
        query = query.Order("products.created_at DESC")
    case "best_selling":
        query = query.Order("products.is_best_seller DESC, products.sold_count DESC")
    default:
        query = query.Order("products.created_at DESC")
    }

    // --- PAGINATION & EXECUTE ---
    offset := (f.Page - 1) * f.Limit
    
    // Query vào Entity trước
    err := query.Limit(f.Limit).Offset(offset).Find(&entities).Error
    if err != nil {
        return nil, 0, err
    }

    // --- MAPPING ENTITY -> DTO ---
    // Bước này xử lý ở Go (nhanh hơn vật lộn với SQL Select phức tạp)
    var result []dto.ProductListResponse
    for _, p := range entities {
        dtoItem := dto.ProductListResponse{
            ID:             p.ID,
            Name:           p.Name,
            Slug:           p.Slug,
            BasePrice:      p.BasePrice,
            Images:         p.Images, // GORM tự parse JSONB
            CategoryName:   p.Category.Name, // Lấy từ Preload
            IsNew:          p.IsNew,
            IsBestSeller:   p.IsBestSeller,
            IsCustomizable: p.IsCustomizable,
        }
        result = append(result, dtoItem)
    }

    return result, total, nil
}

func (r *productRepo) FindBySlug(slug string) (*entity.Product, error) {
    var product entity.Product
    
    // Preload Category: Để lấy tên danh mục
    // Preload Variants: Để khách chọn Size/Màu (Quan trọng cho trang chi tiết)
    err := r.db.Model(&entity.Product{}).
        Preload("Category").
        Preload("Variants", func(db *gorm.DB) *gorm.DB {
            // Sắp xếp variants (ví dụ để size S lên trước M, L)
            // Hoặc chỉ lấy những variant còn hàng (tùy logic shop)
            return db.Order("price_adjustment ASC") 
        }).
        Where("slug = ? AND is_active = ?", slug, true). // Chỉ lấy sản phẩm đang Active
        First(&product).Error

    if err != nil {
        return nil, err
    }
    return &product, nil
}

func (r *productRepo) FindByID(id uuid.UUID) (*entity.Product, error) {
	var product entity.Product
	// Preload Category và Variants khi xem chi tiết
	err := r.db.Preload("Category").Preload("Variants").First(&product, id).Error
	return &product, err
}

func (r *productRepo) Update(product *entity.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepo) Delete(id uuid.UUID) error {
	// Xóa cascade (xóa variants trước rồi xóa product)
	return r.db.Select("Variants").Delete(&entity.Product{ID: id}).Error
}

//variant
func (r *productRepo) UpdateVariant(v *entity.ProductVariant) error {
	return r.db.Save(v).Error
}

func (r *productRepo) DeleteVariant(id uuid.UUID) error {
	return r.db.Delete(&entity.ProductVariant{}, id).Error
}

func (r *productRepo) GetVariantByID(id uuid.UUID) (*entity.ProductVariant, error) {
	var v entity.ProductVariant
	err := r.db.First(&v, id).Error
	return &v, err
}