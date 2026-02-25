package dto

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ProductListResponse struct {
    ID           uuid.UUID      `json:"id"`
    Name         string         `json:"name"`
    Slug         string         `json:"slug"`
    BasePrice    float64        `json:"base_price"`
    Images       datatypes.JSON `json:"images"`
    CategoryName string         `json:"category_name"` // Chỉ lấy tên, không lấy cả object Category
    IsNew        bool           `json:"is_new"`
    IsBestSeller bool           `json:"is_best_seller"`
    IsCustomizable bool         `json:"is_customizable"`
}
