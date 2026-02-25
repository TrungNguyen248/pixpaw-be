package service

import (
	"errors"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/dto"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"

	"github.com/google/uuid"
)

type VoucherService interface {
	CreateVoucher(req *CreateVoucherRequest) (*entity.Voucher, error)
	// Hàm này dùng cho API "Check mã" ở Frontend (chưa tạo đơn)
	CalculateDiscount(code string, orderTotal float64, userID *uuid.UUID, phone string) (float64, *entity.Voucher, error)

	//admin
	GetAllVouchers() ([]entity.Voucher, error)
	DeleteVoucher(id uuid.UUID) error
	UpdateVoucher(id uuid.UUID, req *dto.UpdateVoucherRequest) (*entity.Voucher, error)
}

type voucherService struct {
	repo repository.VoucherRepository
	userRepo repository.UserRepository
}

func NewVoucherService(repo repository.VoucherRepository, userRepo repository.UserRepository) VoucherService {
	return &voucherService{repo: repo, userRepo: userRepo}
}

// --- DTO ---
type CreateVoucherRequest struct {
	Code        string  `json:"code" binding:"required"`
	Type        string  `json:"type" binding:"oneof=percentage fixed_amount"`
	Value       float64 `json:"value" binding:"required"`
	MaxDiscount float64 `json:"max_discount"`
	MinOrder    float64 `json:"min_order"`
	MinTier		string  `json:"min_tier"`
	UsageLimit  int     `json:"usage_limit" binding:"required"`
	EndDate     string  `json:"end_date"` // YYYY-MM-DD
}

// --- Logic tính toán ---
func (s *voucherService) CalculateDiscount(code string, orderTotal float64, userID *uuid.UUID, phone string) (float64, *entity.Voucher, error) {
	// 1. Tìm voucher
	v, err := s.repo.GetByCode(code)
	if err != nil {
		return 0, nil, errors.New("mã giảm giá không tồn tại")
	}

	// 2. Validate cơ bản
	if !v.IsActive {
		return 0, nil, errors.New("mã giảm giá đã bị khóa")
	}
	now := time.Now()
	if now.Before(v.StartDate) || now.After(v.EndDate) {
		return 0, nil, errors.New("mã giảm giá chưa bắt đầu hoặc đã hết hạn")
	}
	if v.UsedCount >= v.UsageLimit {
		return 0, nil, errors.New("mã giảm giá đã hết lượt sử dụng")
	}
	if orderTotal < v.MinOrder {
		return 0, nil, errors.New("đơn hàng chưa đạt giá trị tối thiểu để dùng mã này")
	}

	// 3. Validate User (Nếu đã đăng nhập và mã chỉ cho dùng 1 lần)
	// Giả sử logic là mỗi user chỉ được dùng 1 lần
	used, err := s.repo.CheckUsage(v.ID, userID, phone)
    if err != nil {
        return 0, nil, err
    }
    if used {
        return 0, nil, errors.New("bạn (hoặc số điện thoại này) đã sử dụng mã giảm giá này rồi")
    }

	//check min tier
	if v.MinTier != "all" && v.MinTier != "" {
		// Bắt buộc phải đăng nhập mới check được tier
		if userID == nil {
			return 0, nil, errors.New("mã giảm giá này chỉ dành cho thành viên thân thiết, vui lòng đăng nhập")
		}

		// Lấy thông tin User để xem Tier hiện tại
		user, err := s.userRepo.GetByID(*userID)
		if err != nil {
			return 0, nil, errors.New("không tìm thấy thông tin người dùng")
		}

		// So sánh level
		userLevel := entity.GetTierLevel(entity.UserTier(user.CurrentTier))
		reqLevel := entity.GetTierLevel(v.MinTier)

		if userLevel < reqLevel {
			return 0, nil, errors.New("hạng thành viên của bạn chưa đủ để dùng mã này")
		}
	}

	// 4. Tính toán số tiền giảm
	var discountAmount float64
	if v.Type == entity.DiscountFixed {
		discountAmount = v.Value
	} else {
		// Theo phần trăm
		discountAmount = orderTotal * (v.Value / 100)
		// Kiểm tra Max Discount (ví dụ giảm 10% nhưng tối đa 50k)
		if v.MaxDiscount > 0 && discountAmount > v.MaxDiscount {
			discountAmount = v.MaxDiscount
		}
	}

	// Không được giảm quá giá trị đơn hàng
	if discountAmount > orderTotal {
		discountAmount = orderTotal
	}

	return discountAmount, v, nil
}

func (s *voucherService) CreateVoucher(req *CreateVoucherRequest) (*entity.Voucher, error) {
	// Parse Time string -> time.Time
	end, _ := time.Parse("2006-01-02", req.EndDate)
	
	v := &entity.Voucher{
		Code:        req.Code,
		Type:        entity.VoucherType(req.Type),
		Value:       req.Value,
		MaxDiscount: req.MaxDiscount,
		MinOrder:    req.MinOrder,
		MinTier: 	 entity.UserTier(req.MinTier),
		UsageLimit:  req.UsageLimit,
		StartDate:   time.Now(), // Mặc định active ngay
		EndDate:     end,
	}
	return v, s.repo.Create(v)
}

//admin
func (s *voucherService) GetAllVouchers() ([]entity.Voucher, error) {
	return s.repo.GetAll()
}

func (s *voucherService) DeleteVoucher(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *voucherService) UpdateVoucher(id uuid.UUID, req *dto.UpdateVoucherRequest) (*entity.Voucher, error) {
	// 1. Tìm Voucher cũ
	v, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("voucher không tồn tại")
	}

	// 2. Cập nhật các trường (Chỉ cập nhật nếu có dữ liệu gửi lên)
	// Lưu ý: Logic dưới đây là ghi đè tất cả các trường gửi lên
	if req.Code != "" {
		// (Optional) Có thể check trùng Code nếu code bị thay đổi
		v.Code = req.Code
	}
	if req.Type != "" {
		v.Type = entity.VoucherType(req.Type)
	}
	// Với số, nếu muốn cho phép update về 0, frontend phải gửi số 0.
	v.Value = req.Value
	v.MaxDiscount = req.MaxDiscount
	v.MinOrder = req.MinOrder
	v.UsageLimit = req.UsageLimit
	
	if req.MinTier != "" {
		v.MinTier = entity.UserTier(req.MinTier)
	}

	if req.EndDate != "" {
		end, err := time.Parse("2006-01-02", req.EndDate)
		if err == nil {
			v.EndDate = end
		}
	}

	// Cập nhật trạng thái Active/Inactive
	if req.IsActive != nil {
		v.IsActive = *req.IsActive
	}

	// 3. Lưu vào DB
	return v, s.repo.Update(v)
}