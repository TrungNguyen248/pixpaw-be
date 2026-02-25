package repository

import (
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UploadRepository interface {
	Create(upload *entity.UserUpload) error
	GetGallery(userID uuid.UUID, sessionID string) ([]entity.UserUpload, error)

	//admin
	GetUploadsForAdmin(page, limit int) ([]entity.UserUpload, int64, error)
	GetUnusedUploads() ([]entity.UserUpload, error)
	DeleteUploads(ids []uuid.UUID) error
}

type uploadRepo struct {
	db *gorm.DB
}

func NewUploadRepository(db *gorm.DB) UploadRepository {
	return &uploadRepo{db: db}
}

func (r *uploadRepo) Create(upload *entity.UserUpload) error {
	return r.db.Create(upload).Error
}

func (r *uploadRepo) GetGallery(userID uuid.UUID, sessionID string) ([]entity.UserUpload, error) {
	var uploads []entity.UserUpload
	query := r.db.Model(&entity.UserUpload{}).Order("created_at DESC").Limit(20) // Lấy 20 ảnh gần nhất

	if userID != uuid.Nil {
		// Nếu là User: Lấy theo UserID HOẶC SessionID (để gộp ảnh lúc chưa login)
		query = query.Where("user_id = ? OR session_id = ?", userID, sessionID)
	} else {
		// Nếu là Guest: Chỉ lấy theo SessionID
		query = query.Where("session_id = ?", sessionID)
	}

	err := query.Find(&uploads).Error
	return uploads, err
}

//admin
func (r *uploadRepo) GetUploadsForAdmin(page, limit int) ([]entity.UserUpload, int64, error) {
	var uploads []entity.UserUpload
	var total int64

	// Đếm tổng
	if err := r.db.Model(&entity.UserUpload{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Phân trang
	offset := (page - 1) * limit
	err := r.db.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&uploads).Error

	return uploads, total, err
}

// Lấy ảnh rác (Chưa dùng và tạo quá 24h trước)
func (r *uploadRepo) GetUnusedUploads() ([]entity.UserUpload, error) {
	var uploads []entity.UserUpload
	
	// Thời điểm 24h trước
	expiredTime := time.Now().Add(-24 * time.Hour)

	err := r.db.Where("is_used = ? AND created_at < ?", false, expiredTime).
		Find(&uploads).Error
		
	return uploads, err
}

// Xóa nhiều ảnh khỏi DB
func (r *uploadRepo) DeleteUploads(ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.Delete(&entity.UserUpload{}, ids).Error
}