package repository

import (
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartRepository interface {
	GetCartByUserID(userID uuid.UUID) (*entity.Cart, error)
	AddItem(item *entity.CartItem) error
	UpdateItemQty(itemID uuid.UUID, quantity int) error
	RemoveItem(itemID uuid.UUID) error
	ClearCart(cartID uuid.UUID) error
	
	// Helper: Tìm item xem đã có trong giỏ chưa (để cộng dồn số lượng)
	FindItemInCart(cartID uuid.UUID, variantID uuid.UUID) (*entity.CartItem, error)
}

type cartRepo struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepo{db: db}
}

func (r *cartRepo) GetCartByUserID(userID uuid.UUID) (*entity.Cart, error) {
	var cart entity.Cart
	
	err := r.db.
		// Load Items trong Cart
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at desc")
		}).
		// Load Variant trong Items
		Preload("Items.ProductVariant"). 
		// [QUAN TRỌNG] Load Product cha từ Variant
		// Nhờ bước 1, GORM mới hiểu field "Product" trong "ProductVariant" là gì
		Preload("Items.ProductVariant.Product"). 
		
		Where(entity.Cart{UserID: userID}).
		FirstOrCreate(&cart).Error
		
	return &cart, err
}

func (r *cartRepo) FindItemInCart(cartID uuid.UUID, variantID uuid.UUID) (*entity.CartItem, error) {
	var item entity.CartItem
	err := r.db.Where("cart_id = ? AND product_variant_id = ?", cartID, variantID).First(&item).Error
	return &item, err
}

func (r *cartRepo) AddItem(item *entity.CartItem) error {
	return r.db.Create(item).Error
}

func (r *cartRepo) UpdateItemQty(itemID uuid.UUID, quantity int) error {
	return r.db.Model(&entity.CartItem{}).Where("id = ?", itemID).Update("quantity", quantity).Error
}

func (r *cartRepo) RemoveItem(itemID uuid.UUID) error {
	return r.db.Delete(&entity.CartItem{}, itemID).Error
}

func (r *cartRepo) ClearCart(cartID uuid.UUID) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&entity.CartItem{}).Error
}