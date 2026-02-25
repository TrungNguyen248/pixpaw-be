package repository

import (
	"errors"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VoucherRepository interface {
	Create(v *entity.Voucher) error
	GetByCode(code string) (*entity.Voucher, error)
	
	// Kiểm tra xem user này đã dùng mã này chưa
	CheckUsage(voucherID uuid.UUID, userID *uuid.UUID, phone string) (bool, error)
	
	// Đánh dấu đã dùng (Lưu vào bảng UserVoucher + Tăng UsedCount)
	UseVoucher(voucherID uuid.UUID, userID *uuid.UUID, orderID uuid.UUID) error
	//admin
	GetAll() ([]entity.Voucher, error)
	Delete(id uuid.UUID) error
	GetByID(id uuid.UUID) (*entity.Voucher, error)
	Update(v *entity.Voucher) error
}

type voucherRepo struct {
	db *gorm.DB
}

func NewVoucherRepository(db *gorm.DB) VoucherRepository {
	return &voucherRepo{db: db}
}

func (r *voucherRepo) Create(v *entity.Voucher) error {
	return r.db.Create(v).Error
}

func (r *voucherRepo) GetByCode(code string) (*entity.Voucher, error) {
	var v entity.Voucher
	err := r.db.Where("code = ?", code).First(&v).Error
	return &v, err
}

func (r *voucherRepo) CheckUsage(voucherID uuid.UUID, userID *uuid.UUID, phone string) (bool, error) {
	var count int64
	query := r.db.Model(&entity.UserVoucher{}).Where("voucher_id = ?", voucherID)

	if userID != nil {
		// Nếu là thành viên: Check theo UserID
		query = query.Where("user_id = ?", userID)
	} else {
		// Nếu là khách: Check theo GuestPhone
		if phone == "" {
			return false, nil // Không có phone thì không check được -> coi như chưa dùng
		}
		query = query.Where("guest_phone = ?", phone)
	}

	err := query.Count(&count).Error
	return count > 0, err
}

// Transaction quan trọng
func (r *voucherRepo) UseVoucher(voucherID uuid.UUID, userID *uuid.UUID, orderID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Tăng biến đếm atomic (An toàn khi nhiều người mua cùng lúc)
		// UPDATE vouchers SET used_count = used_count + 1 WHERE id = ...
		res := tx.Model(&entity.Voucher{}).
			Where("id = ? AND used_count < usage_limit", voucherID).
			Update("used_count", gorm.Expr("used_count + 1"))

		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("voucher hết lượt sử dụng")
		}

		// 2. Nếu là user đã đăng nhập, lưu lịch sử dùng
		if userID != nil {
			err := tx.Create(&entity.UserVoucher{
				ID:        uuid.New(),
				UserID:    *userID,
				VoucherID: voucherID,
				OrderID:   orderID,
				UsedAt:    time.Now(),
			}).Error
			if err != nil {
				return err
			}
		}

		return nil
	})
}

//admin
func (r *voucherRepo) GetAll() ([]entity.Voucher, error) {
	var vouchers []entity.Voucher
	// Sắp xếp theo ngày tạo mới nhất
	err := r.db.Order("created_at desc").Find(&vouchers).Error
	return vouchers, err
}

func (r *voucherRepo) Delete(id uuid.UUID) error {
	// Xóa theo ID
	return r.db.Delete(&entity.Voucher{}, id).Error
}

func (r *voucherRepo) GetByID(id uuid.UUID) (*entity.Voucher, error) {
	var v entity.Voucher
	if err := r.db.First(&v, id).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *voucherRepo) Update(v *entity.Voucher) error {
	return r.db.Save(v).Error
}