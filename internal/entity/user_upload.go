package entity

import (
	"time"

	"github.com/google/uuid"
)

type UserUpload struct {
	ID        uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`     // Null nếu là Guest
	SessionID string     `gorm:"type:varchar(100);index" json:"session_id"`    // Dùng cho Guest
	PublicID  string     `gorm:"type:varchar(255)" json:"public_id"`           // ID trên Cloudinary
	Url       string     `gorm:"type:text" json:"url"`                         // Link ảnh
	IsUsed    bool       `gorm:"default:false" json:"is_used"`                 // Đã dùng đặt hàng chưa
	CreatedAt time.Time  `json:"created_at"`
}