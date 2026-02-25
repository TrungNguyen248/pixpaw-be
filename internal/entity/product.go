package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Product struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CategoryID     uint           `json:"category_id"`
	Category       Category       `json:"category,omitempty"` // Preload danh mục
	Name           string         `gorm:"not null" json:"name"`
	Slug           string         `gorm:"uniqueIndex;not null" json:"slug"`
	Description    string         `json:"description"`
	BasePrice      float64        `gorm:"not null" json:"base_price"`
	
	// Lưu mảng URL ảnh: ["https://s3.../img1.jpg", "..."]
	Images         datatypes.JSON `gorm:"type:jsonb" json:"images"` 

	IsCustomizable bool           `gorm:"default:false" json:"is_customizable"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`

	// Quan hệ 1-n: Một sản phẩm có nhiều biến thể (Size M đỏ, Size L xanh...)
	Variants       []ProductVariant `gorm:"foreignKey:ProductID" json:"variants"`

	SoldCount    int  `gorm:"default:0" json:"sold_count"`     // Số lượng đã bán (Auto)
	IsBestSeller bool `gorm:"default:false" json:"is_best_seller"` // Admin set thủ công
	IsNew        bool `gorm:"default:false" json:"is_new"`         // Admin set thủ công

	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

type ProductVariant struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID      uuid.UUID `gorm:"type:uuid" json:"product_id"`
	Product        Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	SkuCode        string    `gorm:"uniqueIndex" json:"sku_code"` // Mã kho: BAG-CANVAS-TRANG
	Size           string    `json:"size"`                        // S, M, L, XL
	Color          string    `json:"color"`                       // Red, #FF0000
	Image          string    `json:"image"`                       
	StockQuantity  int       `gorm:"default:0" json:"stock_quantity"`
	PriceAdjustment float64  `gorm:"default:0" json:"price_adjustment"` // Cộng thêm tiền so với BasePrice
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return
}

func (pv *ProductVariant) BeforeCreate(tx *gorm.DB) (err error) {
	if pv.ID == uuid.Nil {
		pv.ID = uuid.New()
	}
	return
}