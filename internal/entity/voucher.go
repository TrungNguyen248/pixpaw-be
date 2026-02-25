package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VoucherType string

const (
	DiscountPercent VoucherType = "percentage"   // Giảm theo %
	DiscountFixed   VoucherType = "fixed_amount" // Giảm tiền mặt (ví dụ 50k)
)

type Voucher struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	Code        string      `gorm:"uniqueIndex;not null" json:"code"` // Mã nhập: SAVE20
	Description string      `json:"description"`
	
	Type        VoucherType `gorm:"default:'percentage'" json:"type"`
	Value       float64     `gorm:"not null" json:"value"` // 10 (10%) hoặc 50000 (50k)
	
	MaxDiscount float64     `json:"max_discount"`  // Giảm tối đa bao nhiêu (chỉ dùng cho %)
	MinOrder    float64     `gorm:"default:0" json:"min_order"` // Đơn tối thiểu

	MinTier UserTier `gorm:"type:varchar(20);default:'all'" json:"min_tier"`

	StartDate   time.Time   `json:"start_date"`
	EndDate     time.Time   `json:"end_date"`
	
	UsageLimit  int         `json:"usage_limit"`   // Tổng số lượt dùng toàn hệ thống
	UsedCount   int         `gorm:"default:0" json:"used_count"`

	IsActive    bool        `gorm:"default:true" json:"is_active"`
	
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Bảng phụ: Lưu lịch sử ai đã dùng mã nào
type UserVoucher struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"index;default:null"`
	GuestPhone string    `gorm:"index;size:100"`
	VoucherID uuid.UUID `gorm:"index"`
	OrderID   uuid.UUID `gorm:"index"` // Mã này dùng cho đơn nào
	UsedAt    time.Time
}

func (v *Voucher) BeforeCreate(tx *gorm.DB) (err error) {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return
}