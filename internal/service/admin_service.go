package service

import (
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
)

type AdminService interface {
	GetDashboardStats() (*DashboardStatsRes, error)
	GetRevenueChart() ([]repository.RevenueChartItem, error)
}

// DTO Response
type DashboardStatsRes struct {
	TotalRevenue float64 `json:"revenue"`
	TotalOrders  int64   `json:"orders"`
	TotalUsers   int64   `json:"users"`
	TotalFiles   int64   `json:"total_files"`
}

type adminService struct {
	repo repository.AdminRepository
}

func NewAdminService(repo repository.AdminRepository) AdminService {
	return &adminService{repo: repo}
}

func (s *adminService) GetDashboardStats() (*DashboardStatsRes, error) {
	// Dùng goroutine để chạy song song các query nếu muốn tối ưu tốc độ (optional)
	revenue, _ := s.repo.GetTotalRevenue()
	orders, _ := s.repo.CountOrders()
	users, _ := s.repo.CountUsers()
	files, _ := s.repo.CountUploads()

	return &DashboardStatsRes{
		TotalRevenue: revenue,
		TotalOrders:  orders,
		TotalUsers:   users,
		TotalFiles:   files,
	}, nil
}

func (s *adminService) GetRevenueChart() ([]repository.RevenueChartItem, error) {
	// Lấy dữ liệu 7 ngày gần nhất
	return s.repo.GetRevenueByDate(7)
}