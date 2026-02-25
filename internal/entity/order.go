package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Enum trạng thái đơn hàng
const (
	OrderStatusPending   = "pending"
	OrderStatusPaid      = "paid"
	OrderStatusConfirmed = "confirmed"
	OrderStatusShipping  = "shipping"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)

type Order struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID *uuid.UUID `gorm:"type:uuid;default:null" json:"user_id"`
	User   User      `json:"user,omitempty"` // Preload user info

	Status string `gorm:"default:'pending'" json:"status"`

	// Money
	TotalAmount    float64 `gorm:"not null" json:"total_amount"`    // Tổng tiền hàng
	ShippingFee    float64 `gorm:"default:0" json:"shipping_fee"`   // Phí ship
	DiscountAmount float64 `gorm:"default:0" json:"discount_amount"` // Giảm giá
	FinalAmount    float64 `gorm:"not null" json:"final_amount"`     // Khách phải trả

	VoucherID *uuid.UUID `gorm:"type:uuid;default:null" json:"voucher_id,omitempty"`

	PaymentMethod string `json:"payment_method"` // 'cod', 'banking'

	// Snapshot Address (Lưu cứng địa chỉ lúc đặt)
	ShippingName    string `json:"shipping_name"`
	ShippingPhone   string `json:"shipping_phone"`
	ShippingAddress string `json:"shipping_address"`
	Note            string `json:"note"`

	// Quan hệ 1-n
	Items []OrderItem `gorm:"foreignKey:OrderID" json:"items"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	GuestEmail string `json:"guest_email,omitempty"`
}

type OrderItem struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID uuid.UUID `gorm:"type:uuid" json:"order_id"`

	// Liên kết biến thể sản phẩm (Size/Màu)
	ProductVariantID uuid.UUID      `gorm:"type:uuid" json:"product_variant_id"`
	ProductVariant   ProductVariant `json:"product_variant,omitempty"`

	// Snapshot thông tin sản phẩm (đề phòng Admin sửa giá/tên sau này)
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"` // Giá tại thời điểm mua

	// --- CUSTOM 3D DATA ---
	// Nếu mua áo thường -> null
	// Nếu mua túi custom -> Chứa JSON vị trí sticker
	CustomDesignData   datatypes.JSON `gorm:"type:jsonb" json:"custom_design_data"`
	CustomPreviewImage string         `json:"custom_preview_image"` // URL ảnh 3D
}

func (o *Order) BeforeCreate(tx *gorm.DB) (err error) {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return
}

func (oi *OrderItem) BeforeCreate(tx *gorm.DB) (err error) {
	if oi.ID == uuid.Nil {
		oi.ID = uuid.New()
	}
	return
}