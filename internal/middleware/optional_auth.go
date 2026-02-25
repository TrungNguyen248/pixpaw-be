package middleware

import (
	"strings"

	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/TrungNguyen248/pixpaw-be/pkg/utils"

	"github.com/gin-gonic/gin"
)

func OptionalAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		
		// Trường hợp 1: Không gửi Token -> Là Guest -> Cho qua luôn
		if authHeader == "" {
			c.Next()
			return
		}

		// Trường hợp 2: Có gửi Token -> Cố gắng validate
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			claims, err := utils.ValidateToken(parts[1], cfg.JWTSecret)
			if err == nil {
				// Token ngon -> Lưu UserID vào context
				c.Set("userID", claims.UserID)
				c.Set("role", claims.Role)
			}
			// Nếu Token lỗi, ta có thể chọn:
			// Cách A: Báo lỗi 401 (Khuyên dùng: Đã gửi token là phải đúng)
			// Cách B: Coi như Guest (Token hết hạn coi như khách vãng lai)
		}

		c.Next()
	}
}