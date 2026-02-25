package repository

import (
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Định nghĩa Interface: Những hành động có thể làm với User
type UserRepository interface {
	Create(user *entity.User) error
	GetByEmail(email string) (*entity.User, error)
	GetByID(id uuid.UUID) (*entity.User, error)
	Update(user *entity.User) error
	AddPoints(userID uuid.UUID, amount float64) error

	//admin
	GetUsersForAdmin(page, limit int, keyword string) ([]entity.User, int64, error)
}

// Struct implement Interface
type userRepo struct {
	db *gorm.DB
}

// Constructor để khởi tạo Repo
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

// --- Implementation ---

// 1. Tạo user mới
func (r *userRepo) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

// 2. Tìm user theo Email (Dùng cho Login)
func (r *userRepo) GetByEmail(email string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 3. Tìm user theo ID (Dùng cho Get Profile)
func (r *userRepo) GetByID(id uuid.UUID) (*entity.User, error) {
	var user entity.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 4. Cập nhật thông tin User (Lưu toàn bộ struct)
func (r *userRepo) Update(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *userRepo) AddPoints(userID uuid.UUID, amount float64) error {
	// 1. Tìm User
	user, err := r.GetByID(userID)
	if err != nil {
		return err
	}

	// 2. Cộng điểm (Ép kiểu float -> int)
	user.LoyaltyPoints += int(amount)

	// 3. Tính lại hạng mới dựa trên điểm vừa cộng
	newTier := entity.CalculateTier(user.LoyaltyPoints)

	// 4. Chỉ update nếu hạng thay đổi (để tối ưu)
	if newTier != user.CurrentTier {
		user.CurrentTier = newTier
		// Có thể bắn Notification: "Chúc mừng bạn lên hạng Gold!" ở đây
	}

	// 5. Lưu lại
	return r.db.Save(user).Error
}
//admin
func (r *userRepo) GetUsersForAdmin(page, limit int, keyword string) ([]entity.User, int64, error) {
	var users []entity.User
	var total int64

	query := r.db.Model(&entity.User{})

	// Filter theo Keyword (Email, Tên hoặc SĐT)
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("email LIKE ? OR full_name LIKE ? OR phone LIKE ?", like, like, like)
	}

	// Đếm tổng
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Phân trang & Sắp xếp mới nhất
	offset := (page - 1) * limit
	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	return users, total, err
}