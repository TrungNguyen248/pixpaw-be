package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Các hằng số ENUM (như đã thiết kế ở bước DB Schema)
const (
	UserStatusPending  = "pending"
	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"

	TierStandard UserTier = "standard"
	TierBronze   UserTier = "bronze"
	TierSilver   UserTier = "silver"
	TierGold     UserTier = "gold"
	TierDiamond  UserTier = "diamond"

	PointBronze = 1000000  // 1 triệu lên Bronze
	PointSilver = 5000000  // 5 triệu lên Silver
	PointGold   = 10000000 // 10 triệu lên Gold
)

type UserTier string

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"` // json:"-" để không bao giờ trả về password cho client
	Role         string    `gorm:"default:'user'" json:"role"`

	// Status & Tier
	Status        string `gorm:"default:'pending'" json:"status"`
	LoyaltyPoints int    `gorm:"default:0" json:"loyalty_points"`
	CurrentTier   UserTier `gorm:"default:'standard'" json:"current_tier"`

	// Profile & Address (Gộp)
	FullName    string `json:"full_name"`
	Phone       string `json:"phone"`
	AddressLine string `json:"address_line"`
	Ward        string `json:"ward"`
	District    string `json:"district"`
	City        string `json:"city"`
	AvatarURL   string `json:"avatar_url"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Hook: Tự động tạo UUID trước khi tạo user mới
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}

func CalculateTier(points int) UserTier {
	if points >= PointGold {
		return TierGold
	}
	if points >= PointSilver {
		return TierSilver
	}
	if points >= PointBronze {
		return TierBronze
	}
	return TierStandard
}
func GetTierLevel(tier UserTier) int {
	switch tier {
	case TierBronze:
		return 1
	case TierSilver:
		return 2
	case TierGold:
		return 3
	case TierDiamond:
		return 4
	default:
		return 0 // Standard hoặc "all"
	}
}