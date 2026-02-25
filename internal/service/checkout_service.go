package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/google/uuid"
)

type CheckoutService interface {
	InitSession(ctx context.Context, userID uuid.UUID, reqItems []entity.CheckoutItemReq) (string, error)
	GetSession(ctx context.Context, sessionID string) (*entity.CheckoutSession, error)
}

type checkoutService struct {
	checkoutRepo repository.CheckoutRepository
	productRepo  repository.ProductRepository
}

func NewCheckoutService(cRepo repository.CheckoutRepository, pRepo repository.ProductRepository) CheckoutService {
	return &checkoutService{
		checkoutRepo: cRepo,
		productRepo:  pRepo,
	}
}

func (s *checkoutService) InitSession(ctx context.Context, userID uuid.UUID, reqItems []entity.CheckoutItemReq) (string, error) {
	var sessionItems []entity.CheckoutItem
	var total float64 = 0

	for _, req := range reqItems {
		// 1. Lấy thông tin Variant từ DB (để lấy Color, Size, PriceAdjustment, Stock)
		variant, err := s.productRepo.GetVariantByID(req.VariantID)
		if err != nil {
			return "", errors.New("Sản phẩm (Variant) không tồn tại hoặc đã bị xóa: " + req.VariantID.String())
		}

		// 2. Lấy thông tin Product cha từ DB (để lấy BasePrice, Name, Image)
		product, err := s.productRepo.FindByID(variant.ProductID)
		if err != nil {
			return "", errors.New("Sản phẩm gốc không tồn tại: " + variant.ProductID.String())
		}

		// 3. Validate Tồn kho
		if variant.StockQuantity < req.Quantity {
			return "", errors.New("Sản phẩm " + product.Name + " (" + variant.Color + " / " + variant.Size + ") không đủ số lượng tồn kho")
		}

		// 4. Tính toán giá chuẩn (Backend Calculator)
		// Giá = Giá gốc sản phẩm + Phần điều chỉnh của biến thể
		finalPrice := product.BasePrice + variant.PriceAdjustment
		lineTotal := finalPrice * float64(req.Quantity)

		// 5. Chọn ảnh hiển thị
		// Ưu tiên ảnh của Variant, nếu không có thì lấy ảnh đầu tiên của Product
		displayImage := variant.Image
		if displayImage == "" {
			// Product.Images là []byte (JSONB), cần parse ra []string
			var images []string
			// Thử Unmarshal, nếu lỗi hoặc rỗng thì bỏ qua
			if err := json.Unmarshal(product.Images, &images); err == nil {
				if len(images) > 0 {
					displayImage = images[0] // Lấy ảnh đầu tiên
				}
			}
		}

		if displayImage == "" {
			displayImage = "https://via.placeholder.com/150" 
		}

		// 6. Tạo Item cho Session
		sessionItems = append(sessionItems, entity.CheckoutItem{
			VariantID: req.VariantID,
			Name:      product.Name,
			Image:     displayImage,
			Color:     variant.Color,
			Size:      variant.Size,
			Price:     finalPrice,
			Quantity:  req.Quantity,
			SubTotal:  lineTotal,
		})

		total += lineTotal
	}

	// 7. Tạo Session ID và Object
	sessionID := uuid.New().String()
	session := &entity.CheckoutSession{
		SessionID: sessionID,
		UserID:    userID,
		Items:     sessionItems,
		Total:     total,
		CreatedAt: time.Now().Unix(),
	}

	// 8. Lưu vào Redis (30 phút hết hạn)
	err := s.checkoutRepo.SaveSession(ctx, session, 30*time.Minute)
	if err != nil {
		return "", err
	}

	return sessionID, nil
}

func (s *checkoutService) GetSession(ctx context.Context, sessionID string) (*entity.CheckoutSession, error) {
	return s.checkoutRepo.GetSession(ctx, sessionID)
}