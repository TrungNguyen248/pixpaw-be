package service

import (
	"encoding/json"
	"errors"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

type CartService interface {
	GetCart(userID uuid.UUID) (*CartResponse, error)
	AddToCart(userID uuid.UUID, req *AddToCartRequest) error
	UpdateItem(userID uuid.UUID, itemID uuid.UUID, quantity int) error
	RemoveItem(userID uuid.UUID, itemID uuid.UUID) error
}

type cartService struct {
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository // Cần để check tồn kho
}

func NewCartService(cartRepo repository.CartRepository, prodRepo repository.ProductRepository) CartService {
	return &cartService{cartRepo: cartRepo, productRepo: prodRepo}
}

// --- DTO ---
type AddToCartRequest struct {
	ProductVariantID uuid.UUID `json:"product_variant_id" binding:"required"`
	Quantity         int       `json:"quantity" binding:"required,min=1"`
	CustomDesignData   interface{} `json:"custom_design_data"` // Dùng interface{} để nhận JSON object bất kỳ
    CustomPreviewImage string      `json:"custom_preview_image"`
}

type CartResponse struct {
	ID          uuid.UUID      `json:"id"`
	TotalAmount float64        `json:"total_amount"`
	TotalItem   int            `json:"total_item"`
	Items       []CartItemResp `json:"items"`
}

type CartItemResp struct {
	ID           uuid.UUID `json:"id"`
	VariantID	 uuid.UUID `json:"variant_id"`
	ProductName  string    `json:"product_name"`
	VariantImage string    `json:"variant_image"` // Ảnh
	Size         string    `json:"size"`
	Color        string    `json:"color"`
	Price        float64   `json:"price"`
	Quantity     int       `json:"quantity"`
	SubTotal     float64   `json:"sub_total"`
	CustomDesignData   interface{} `json:"custom_design_data"`
    CustomPreviewImage string      `json:"custom_preview_image"`
}

// --- IMPL ---

func (s *cartService) GetCart(userID uuid.UUID) (*CartResponse, error) {
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		return nil, err
	}

	res := &CartResponse{
		ID:    cart.ID,
		Items: []CartItemResp{},
	}

	for _, item := range cart.Items {
		// [THAY ĐỔI] Lấy dữ liệu trực tiếp từ Preload (Không cần gọi DB query lại)
		// Vì bước 1 và 2 đã load sẵn Product vào trong ProductVariant rồi
		variant := item.ProductVariant
		product := variant.Product // Dữ liệu Product cha nằm ở đây

		// Nếu lỡ dữ liệu lỗi (variant mồ côi không có cha), cần check
		if product.ID == uuid.Nil {
			continue // Hoặc xử lý lỗi tùy ý
		}
		
		price := product.BasePrice + variant.PriceAdjustment
		subTotal := price * float64(item.Quantity)

		res.TotalAmount += subTotal
		res.TotalItem += item.Quantity

		// Xử lý lấy ảnh đầu tiên (vì Images là JSON array)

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

		res.Items = append(res.Items, CartItemResp{
			ID:           item.ID,
			ProductName:  product.Name, // Lấy tên từ Product cha
			Size:         variant.Size,
			Color:        variant.Color,
			Price:        price,
			Quantity:     item.Quantity,
			SubTotal:     subTotal,
			VariantID:    variant.ID,
			VariantImage: displayImage,
			CustomDesignData:   item.CustomDesignData, // GORM tự unmarshal JSONB ra interface
        	CustomPreviewImage: item.CustomPreviewImage,
		})
	}

	return res, nil
}

func (s *cartService) AddToCart(userID uuid.UUID, req *AddToCartRequest) error {
	// 1. Check tồn kho
	variant, err := s.productRepo.GetVariantByID(req.ProductVariantID)
	if err != nil {
		return errors.New("sản phẩm không tồn tại")
	}
	if variant.StockQuantity < req.Quantity {
		return errors.New("sản phẩm không đủ hàng")
	}

	// 2. Lấy Cart
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil { return err }

	// 3. Xử lý dữ liệu Custom
	var designJSON datatypes.JSON
    hasCustom := false
    
    if req.CustomDesignData != nil {
        bytes, _ := json.Marshal(req.CustomDesignData)
        // Nếu JSON không rỗng (khác "{}") thì coi là có custom
        if len(bytes) > 2 { 
            designJSON = bytes
            hasCustom = true
        }
    }

	
	if !hasCustom {
        // Logic cũ: Tìm trùng để cộng dồn
        existingItem, err := s.cartRepo.FindItemInCart(cart.ID, req.ProductVariantID)
        if err == nil {
            newQty := existingItem.Quantity + req.Quantity
			if variant.StockQuantity < newQty {
				return errors.New("tổng số lượng vượt quá tồn kho")
			}
			return s.cartRepo.UpdateItemQty(existingItem.ID, newQty)
			}
    }

	// 4. Chưa có -> Tạo mới
	newItem := &entity.CartItem{
        CartID:             cart.ID,
        ProductVariantID:   req.ProductVariantID,
        Quantity:           req.Quantity,
        CustomDesignData:   designJSON,         // Lưu JSON
        CustomPreviewImage: req.CustomPreviewImage, // Lưu ảnh preview
    }
    return s.cartRepo.AddItem(newItem)
}

func (s *cartService) UpdateItem(userID uuid.UUID, itemID uuid.UUID, quantity int) error {
	if quantity <= 0 {
		return s.RemoveItem(userID, itemID)
	}
	// Nên check logic xem itemID có thuộc cart của userID này không (bảo mật)
	return s.cartRepo.UpdateItemQty(itemID, quantity)
}

func (s *cartService) RemoveItem(userID uuid.UUID, itemID uuid.UUID) error {
	return s.cartRepo.RemoveItem(itemID)
}