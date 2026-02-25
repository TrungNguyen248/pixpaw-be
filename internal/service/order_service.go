package service

import (
	"encoding/json"
	"errors"
	"math"

	"github.com/TrungNguyen248/pixpaw-be/internal/dto"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type OrderService interface {
	CreateOrder(userID *uuid.UUID, req *CreateOrderRequest) (*entity.Order, error)
	GetMyOrders(userID uuid.UUID) ([]entity.Order, error)
	UpdateOrderStatus(orderID uuid.UUID, status string) error
	//admin
	GetOrdersForAdmin(page, limit int, status, keyword string) (*dto.PaginationResult, error)
	GetOrderDetail(orderID uuid.UUID) (*entity.Order, error)
}

type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
	voucherRepo repository.VoucherRepository // MỚI
	voucherService VoucherService
	userRepo repository.UserRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository, voucherRepo repository.VoucherRepository, voucherService VoucherService, userRepo repository.UserRepository,) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		voucherRepo: voucherRepo,
		voucherService: voucherService,
		userRepo: userRepo,
	}
}

// --- DTO ---
type OrderItemRequest struct {
	ProductVariantID string      `json:"product_variant_id" binding:"required"`
	Quantity         int         `json:"quantity" binding:"required,min=1"`
	CustomDesign     interface{} `json:"custom_design_data"` // JSON Object
	CustomPreview    string      `json:"custom_preview_image"`
}

type CreateOrderRequest struct {
	ShippingName    string             `json:"shipping_name" binding:"required"`
	ShippingPhone   string             `json:"shipping_phone" binding:"required"`
	ShippingAddress string             `json:"shipping_address" binding:"required"`
	Note            string             `json:"note"`
	PaymentMethod   string             `json:"payment_method" binding:"required"`
	Items           []OrderItemRequest `json:"items" binding:"required,dive"`
	GuestEmail      string             `json:"guest_email"`
	VoucherCode string `json:"voucher_code"`
}

// --- Implementation ---

func (s *orderService) CreateOrder(userID *uuid.UUID, req *CreateOrderRequest) (*entity.Order, error) {
	// 1. Khởi tạo Order entity
	order := &entity.Order{
		UserID:          userID,
		GuestEmail:      req.GuestEmail,
		Status:          entity.OrderStatusPending,
		ShippingName:    req.ShippingName,
		ShippingPhone:   req.ShippingPhone,
		ShippingAddress: req.ShippingAddress,
		Note:            req.Note,
		PaymentMethod:   req.PaymentMethod,
		TotalAmount:     0,
		FinalAmount:     0,
	}

	// 2. Duyệt qua từng Item request để validate và tính tiền
	for _, itemReq := range req.Items {
		variantID, _ := uuid.Parse(itemReq.ProductVariantID)
		
		// Tìm Variant trong DB để lấy giá chuẩn (Không tin giá từ Client)
		variant, err := s.productRepo.GetVariantByID(variantID) 
		if err != nil {
			return nil, errors.New("Sản phẩm không tồn tại hoặc đã bị xóa")
		}

		// Tính giá: BasePrice + Adjustment
		// Cần query Product cha để lấy BasePrice
		product, _ := s.productRepo.FindByID(variant.ProductID)
		price := product.BasePrice + variant.PriceAdjustment

		// Convert Custom Design Data
		var designJSON datatypes.JSON
		if itemReq.CustomDesign != nil {
			bytes, _ := json.Marshal(itemReq.CustomDesign)
			designJSON = bytes
		}

		// Tạo OrderItem entity
		orderItem := entity.OrderItem{
			ProductVariantID:   variantID,
			ProductName:        product.Name + " (" + variant.Size + " - " + variant.Color + ")",
			Quantity:           itemReq.Quantity,
			Price:              price,
			CustomDesignData:   designJSON,
			CustomPreviewImage: itemReq.CustomPreview,
		}

		// Cộng dồn tổng tiền
		order.TotalAmount += price * float64(itemReq.Quantity)
		order.Items = append(order.Items, orderItem)
	}

	// 2.1 Áp dụng Voucher nếu có
	if req.VoucherCode != "" {
        // Tái sử dụng hàm check logic (hết hạn, min order...)
        discount, voucher, err := s.voucherService.CalculateDiscount(req.VoucherCode, order.TotalAmount, userID, req.ShippingPhone)
        if err != nil {
            return nil, err // Trả lỗi nếu voucher không hợp lệ
        }
        
        // Gán vào Order
        order.VoucherID = &voucher.ID
        order.DiscountAmount = discount
    }

	// 3. Tính Final Amount (Sau này trừ Voucher ở đây)
	order.FinalAmount = order.TotalAmount + order.ShippingFee - order.DiscountAmount
	if order.FinalAmount < 0 { order.FinalAmount = 0 }
	// 4. Gọi Repo transaction
	err := s.orderRepo.CreateOrder(order)
	return order, err
}

func (s *orderService) GetMyOrders(userID uuid.UUID) ([]entity.Order, error) {
	return s.orderRepo.GetOrdersByUserID(userID)
}

func (s *orderService) UpdateOrderStatus(orderID uuid.UUID, status string) error {
	// 1. Lấy đơn hàng
	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return errors.New("đơn hàng không tồn tại")
	}

	// 2. Kiểm tra logic trạng thái
	if order.Status == entity.OrderStatusCompleted {
		return errors.New("đơn hàng đã hoàn tất, không thể thay đổi trạng thái")
	}

	// 3. Cập nhật trạng thái
	oldStatus := order.Status
	order.Status = status

	// [QUAN TRỌNG] Nếu trạng thái mới là COMPLETED -> Cộng điểm
	if status == entity.OrderStatusCompleted && oldStatus != entity.OrderStatusCompleted {
		// Chỉ cộng điểm nếu đơn hàng có User (không phải khách vãng lai)
		if order.UserID != nil {
            // Cộng điểm bằng đúng số tiền khách trả (FinalAmount)
			err := s.userRepo.AddPoints(*order.UserID, order.FinalAmount)
			if err != nil {
				// Log lỗi lại nhưng không chặn việc update status
				// logger.Log.Error("Lỗi cộng điểm loyalty", zap.Error(err))
			}
		}
	}
    
    // Nếu status là Cancelled -> Cần logic hoàn kho (nếu muốn làm kỹ)

	// 4. Lưu Order update
    // Bạn cần viết thêm hàm UpdateStatus trong orderRepo nhé
	return s.orderRepo.UpdateStatus(order.ID, status)
}

//admin
func (s *orderService) GetOrdersForAdmin(page, limit int, status, keyword string) (*dto.PaginationResult, error) {
	if page < 1 { page = 1 }
	if limit < 1 { limit = 10 }

	orders, total, err := s.orderRepo.GetOrdersForAdmin(page, limit, status, keyword)
	if err != nil {
		return nil, err
	}

	// Tính tổng số trang
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.PaginationResult{
		Data:       orders,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

// [MỚI] Triển khai GetOrderDetail (Wrapper đơn giản gọi repo)
func (s *orderService) GetOrderDetail(orderID uuid.UUID) (*entity.Order, error) {
	return s.orderRepo.GetOrderByIDForAdmin(orderID)
}