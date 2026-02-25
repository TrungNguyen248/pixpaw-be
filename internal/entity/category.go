package entity

import (
	"github.com/gosimple/slug"
	"gorm.io/gorm"
)

type Category struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"size:100;not null" json:"name"`
	Slug     string `gorm:"size:100;uniqueIndex" json:"slug"`
	ParentID *uint  `json:"parent_id"` // Nullable (Nếu là danh mục gốc thì null)

	// Self-referencing (Danh mục con)
	Children []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`

	IsActive bool `gorm:"default:true" json:"is_active"`
}

// Hook: Tự động tạo slug trước khi lưu
// Ví dụ: Name="Túi Vải" -> Slug="tui-vai"
func (c *Category) BeforeSave(tx *gorm.DB) (err error) {
	if c.Slug == "" {
		c.Slug = slug.Make(c.Name)
	}
	return
}