package repository

import (
	"errors"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepository interface {
	CreateOrder(order *entity.Order) error
	GetOrdersByUserID(userID uuid.UUID) ([]entity.Order, error)
	GetOrderByID(id uuid.UUID) (*entity.Order, error)
	UpdateStatus(id uuid.UUID, status string) error
	//admin
	GetOrdersForAdmin(page, limit int, status, keyword string) ([]entity.Order, int64, error)
	GetOrderByIDForAdmin(id uuid.UUID) (*entity.Order, error)
}

type orderRepo struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepo{db: db}
}

// Transaction: Tạo đơn -> Trừ tồn kho
func (r *orderRepo) CreateOrder(order *entity.Order) error {
	// Bắt đầu Transaction
	return r.db.Transaction(func(tx *gorm.DB) error {
		
		// 1. Duyệt qua từng item để trừ tồn kho
		for _, item := range order.Items {
			var variant entity.ProductVariant
			
			// Lock dòng variant lại để tránh Race Condition (nhiều người mua cùng lúc)
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&variant, item.ProductVariantID).Error; err != nil {
				return err
			}

			// Kiểm tra số lượng
			if variant.StockQuantity < item.Quantity {
				return errors.New("Sản phẩm " + item.ProductName + " không đủ hàng tồn kho")
			}

			// Trừ kho
			variant.StockQuantity -= item.Quantity
			if err := tx.Save(&variant).Error; err != nil {
				return err
			}
		}
		
		

		// 1. Tạo Order (GORM tự tạo luôn OrderItems nhờ quan hệ Has Many)
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		// 2 Nếu có Voucher thì xử lý tăng UsedCount và lưu lịch sử UserVoucher
		if order.VoucherID != nil {
            // Logic giống hàm UseVoucher bên VoucherRepo
           	userVoucher := &entity.UserVoucher{
                ID:        uuid.New(),
                VoucherID: *order.VoucherID,
                OrderID:   order.ID,
                UsedAt:    time.Now(),
            }
			if order.UserID != nil {
                // Trường hợp 1: Có User ID
                userVoucher.UserID = *order.UserID
            } else {
                // Trường hợp 2: Khách vãng lai -> Lưu phone từ Order
                // Giả sử entity.Order có trường Guestphone (như đã bàn ở bài Guest Checkout)
                userVoucher.GuestPhone = order.ShippingPhone
            }

            // Chỉ lưu nếu xác định được danh tính (UserID hoặc GuestPhone)
            if userVoucher.UserID != uuid.Nil || userVoucher.GuestPhone != "" {
                if err := tx.Create(userVoucher).Error; err != nil {
                    return err
                }
            }
        }
		// Nếu không lỗi gì -> Commit
		return nil
	})
}

func (r *orderRepo) GetOrdersByUserID(userID uuid.UUID) ([]entity.Order, error) {
	var orders []entity.Order
	// Preload Items để xem chi tiết
	err := r.db.Preload("Items").Preload("Items.ProductVariant").Where("user_id = ?", userID).Order("created_at desc").Find(&orders).Error
	return orders, err
}

func (r *orderRepo) GetOrderByID(id uuid.UUID) (*entity.Order, error) {
	var order entity.Order
	err := r.db.
		Preload("Items").
		Preload("Items.ProductVariant", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped() // [QUAN TRỌNG] Load cả variant đã xóa
		}).
		First(&order, id).Error
		
	return &order, err
}

func (r *orderRepo) UpdateStatus(id uuid.UUID, status string) error {
	return r.db.Model(&entity.Order{}).Where("id = ?", id).Update("status", status).Error
}

//admin
func (r *orderRepo) GetOrdersForAdmin(page, limit int, status, keyword string) ([]entity.Order, int64, error) {
	var orders []entity.Order
	var total int64

	// Khởi tạo query, Preload User để admin biết ai mua
	// Preload Items vừa đủ để đếm số lượng sp, chi tiết xem ở trang Detail
	query := r.db.Model(&entity.Order{}).Preload("User").Preload("Items")

	// 1. Filter theo Status
	if status != "" && status != "ALL" {
		query = query.Where("status = ?", status)
	}

	// 2. Filter theo Keyword (Tìm theo ID đơn hàng hoặc SĐT người nhận)
	if keyword != "" {
		// Lưu ý: ID là UUID, cần cast sang text để LIKE trong Postgres
		// Nếu dùng MySQL thì bỏ ::text
		keywordLike := "%" + keyword + "%"
		query = query.Where("id::text LIKE ? OR shipping_phone LIKE ? OR shipping_name LIKE ?", keywordLike, keywordLike, keywordLike)
	}

	// 3. Đếm tổng số lượng bản ghi (trước khi limit/offset)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 4. Phân trang & Sắp xếp mới nhất trước
	offset := (page - 1) * limit
	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error

	return orders, total, err
}

// Hàm GetOrderByID cũ của bạn đã tốt, nhưng cần đảm bảo Preload User cho Admin xem
func (r *orderRepo) GetOrderByIDForAdmin(id uuid.UUID) (*entity.Order, error) {
	var order entity.Order
	err := r.db.
		Preload("User"). // [BỔ SUNG] Load thêm thông tin User
		Preload("Items").
		Preload("Items.ProductVariant", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped()
		}).
		First(&order, id).Error

	return &order, err
}