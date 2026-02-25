package middleware

import (
	"net/http"

	"github.com/TrungNguyen248/pixpaw-be/pkg/response"

	"github.com/gin-gonic/gin"
)

// AdminOnlyMiddleware: Chặn các request không phải Admin
// Yêu cầu: Phải dùng sau AuthMiddleware (để có thông tin user trong context)
func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Lấy role từ context
		role, exists := c.Get("role")
		if !exists {
			// Trường hợp này xảy ra nếu developer quên gắn AuthMiddleware trước đó
			response.Error(c, http.StatusUnauthorized, "Lỗi xác thực", "User role not found in context")
			return
		}

		// 2. Kiểm tra xem có phải admin không
		// Ép kiểu interface{} sang string
		if role.(string) != "admin" {
			response.Error(c, http.StatusForbidden, "Truy cập bị từ chối", "Bạn không có quyền thực hiện hành động này")
			return
		}

		// 3. Cho phép đi tiếp
		c.Next()
	}
}