package repository

import (
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"gorm.io/gorm"
)

type AdminRepository interface {
	GetTotalRevenue() (float64, error)
	CountOrders() (int64, error)
	CountUsers() (int64, error)
	CountUploads() (int64, error)
	GetRevenueByDate(days int) ([]RevenueChartItem, error)
}

// DTO nội bộ cho Repository trả về
type RevenueChartItem struct {
	Date  string  `json:"date"`
	Total float64 `json:"total"`
}

type adminRepo struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepo{db: db}
}

// 1. Tổng doanh thu (Chỉ tính đơn đã thanh toán/hoàn tất)
func (r *adminRepo) GetTotalRevenue() (float64, error) {
	var total float64
	err := r.db.Model(&entity.Order{}).
		Where("status IN ?", []string{"paid", "confirmed", "shipping", "completed"}).
		Select("COALESCE(SUM(final_amount), 0)").Scan(&total).Error
	return total, err
}

// 2. Đếm tổng đơn hàng
func (r *adminRepo) CountOrders() (int64, error) {
	var count int64
	err := r.db.Model(&entity.Order{}).Count(&count).Error
	return count, err
}

// 3. Đếm tổng user
func (r *adminRepo) CountUsers() (int64, error) {
	var count int64
	err := r.db.Model(&entity.User{}).Count(&count).Error
	return count, err
}

// 4. Đếm tổng file upload
func (r *adminRepo) CountUploads() (int64, error) {
	var count int64
	err := r.db.Model(&entity.UserUpload{}).Count(&count).Error
	return count, err
}

// 5. Biểu đồ doanh thu 7 ngày gần nhất
func (r *adminRepo) GetRevenueByDate(days int) ([]RevenueChartItem, error) {
	var results []RevenueChartItem
	
	// Lưu ý: Cú pháp SQL này dành cho PostgreSQL (TO_CHAR)
	// Nếu dùng MySQL thì sửa thành: DATE_FORMAT(created_at, '%Y-%m-%d')
	
	err := r.db.Model(&entity.Order{}).
		Select("TO_CHAR(created_at, 'YYYY-MM-DD') as date, SUM(final_amount) as total").
		Where("created_at >= ? AND status != 'cancelled'", time.Now().AddDate(0, 0, -days)).
		Group("date").
		Order("date ASC").
		Scan(&results).Error
		
	return results, err
}