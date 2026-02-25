package dto

// Dashboard Stats
type DashboardStatsRes struct {
	TotalRevenue float64 `json:"revenue"`
	TotalOrders  int64   `json:"orders"`
	TotalUsers   int64   `json:"users"`
	TotalFiles   int64   `json:"total_files"`
}

type RevenueChartItem struct {
	Date  string  `json:"date"`
	Total float64 `json:"total"`
}

// Order Management (Admin View)
type AdminOrderListRes struct {
	ID        string  `json:"id"`
	Customer  string  `json:"customer"`
	Phone     string  `json:"phone"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
	ItemCount int     `json:"item_count"`
}

type PaginationRes struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

type PaginationResult struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

type UserPaginationResult struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

type UpdateVoucherRequest struct {
	Code        string  `json:"code"`
	Type        string  `json:"type" binding:"omitempty,oneof=percentage fixed_amount"`
	Value       float64 `json:"value"`
	MaxDiscount float64 `json:"max_discount"`
	MinOrder    float64 `json:"min_order"`
	MinTier     string  `json:"min_tier"`
	UsageLimit  int     `json:"usage_limit"`
	EndDate     string  `json:"end_date"` // YYYY-MM-DD
	IsActive    *bool   `json:"is_active"` // Dùng pointer để check user có gửi true/false không
}