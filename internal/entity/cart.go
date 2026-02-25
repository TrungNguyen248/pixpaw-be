package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Cart struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"type:uuid;uniqueIndex" json:"user_id"` // Mỗi user chỉ có 1 cart
	
	// Has Many CartItems
	Items     []CartItem `gorm:"foreignKey:CartID;constraint:OnDelete:CASCADE" json:"items"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CartItem struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CartID           uuid.UUID      `gorm:"type:uuid;index" json:"cart_id"`
	
	ProductVariantID uuid.UUID      `gorm:"type:uuid" json:"product_variant_id"`
	ProductVariant   ProductVariant `json:"product_variant"` // Preload để lấy giá/size/màu
	
	Quantity         int            `gorm:"default:1" json:"quantity"`

	CustomDesignData   datatypes.JSON `gorm:"type:jsonb" json:"custom_design_data"`
	CustomPreviewImage string         `json:"custom_preview_image"`

	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

func (c *Cart) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}

func (ci *CartItem) BeforeCreate(tx *gorm.DB) (err error) {
	if ci.ID == uuid.Nil {
		ci.ID = uuid.New()
	}
	return
}