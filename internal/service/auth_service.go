package service

import (
	"errors"
	"math"

	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/TrungNguyen248/pixpaw-be/internal/dto"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/pkg/utils"
	"github.com/google/uuid"
)

type AuthService interface {
	Register(req *RegisterRequest) (string, error)
	Login(req *LoginRequest) (string, error)

	// Admin
	GetUsers(page, limit int, keyword string) (*dto.UserPaginationResult, error)
	GetUserDetail(id uuid.UUID) (*entity.User, error)
	UpdateUserStatus(id uuid.UUID, status string) error
}

type authService struct {
	userRepo repository.UserRepository
	config   *config.Config
}

func NewAuthService(userRepo repository.UserRepository, cfg *config.Config) AuthService {
	return &authService{userRepo: userRepo, config: cfg}
}

// --- DTOs (Data Transfer Objects) ---
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"full_name"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// --- Implementation ---

func (s *authService) Register(req *RegisterRequest) (string, error) {
	// 1. Kiểm tra email tồn tại chưa
	if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
		return "", errors.New("Email already exists")
	}

	// 2. Mã hóa mật khẩu
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return "", errors.New("Somethings went wrong")
	}

	// 3. Tạo User entity
	newUser := &entity.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Role:         "user",
		Status:       entity.UserStatusActive,
	}

	// 4. Lưu vào DB
	if err := s.userRepo.Create(newUser); err != nil {
		return "", err
	}

	// 5. Tạo Token luôn để user không cần login lại
	return utils.GenerateToken(newUser.ID, newUser.Role, s.config.JWTSecret)
}

func (s *authService) Login(req *LoginRequest) (string, error) {
	// 1. Tìm user
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return "", errors.New("Invalid email or password")
	}

	// 2. So khớp mật khẩu
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return "", errors.New("Invalid email or password")
	}

	if user.Status == "disabled" {
		return "", errors.New("This account was banned. Contact admin")
	}

	// 3. Tạo Token
	return utils.GenerateToken(user.ID, user.Role, s.config.JWTSecret)
}

//admin
func (s *authService) GetUsers(page, limit int, keyword string) (*dto.UserPaginationResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	users, total, err := s.userRepo.GetUsersForAdmin(page, limit, keyword)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.UserPaginationResult{
		Data:       users,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *authService) GetUserDetail(id uuid.UUID) (*entity.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *authService) UpdateUserStatus(id uuid.UUID, status string) error {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return errors.New("user not found")
	}

	// Validate status
	if status != entity.UserStatusActive && status != entity.UserStatusDisabled && status != entity.UserStatusPending {
		return errors.New("invalid status")
	}

	user.Status = status
	return s.userRepo.Update(user)
}