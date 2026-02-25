package middleware

import (
	"net/http"
	"strings"

	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/pkg/response"
	"github.com/TrungNguyen248/pixpaw-be/pkg/utils"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(cfg *config.Config, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Lấy header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "Yêu cầu xác thực", "Missing Authorization header")
			return
		}

		// 2. Cắt chuỗi "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, http.StatusUnauthorized, "Token không hợp lệ", "Invalid token format")
			return
		}

		// 3. Validate Token
		claims, err := utils.ValidateToken(parts[1], cfg.JWTSecret)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Phiên đăng nhập hết hạn", err.Error())
			return
		}

		userID := claims.UserID
		user, err := userRepo.GetByID(userID)
		if err != nil {
			// Trường hợp User bị xóa khỏi DB
			response.Error(c, http.StatusUnauthorized, "User not found", err.Error())
			return
		}

		if user.Status == entity.UserStatusDisabled {
			response.Error(c, http.StatusUnauthorized, "Tài khoản của bạn đã bị khóa. Vui lòng liên hệ Admin.", "Account was banned")
			return
		}

		// 4. Lưu UserID vào Context để các handler phía sau dùng
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}