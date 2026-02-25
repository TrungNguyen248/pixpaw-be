package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func UploadRateLimiter(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Xác định User (IP hoặc UserID)
		var key string
		var limit int

		// Giả sử bạn đã có middleware Auth gán "userID" vào context
		userID, exists := c.Get("userID")
		
		if exists {
			// User đã đăng nhập: 50 lượt/giờ
			key = fmt.Sprintf("upload_limit:user:%v", userID)
			limit = 50
		} else {
			// Guest: 10 lượt/giờ theo IP
			key = fmt.Sprintf("upload_limit:ip:%s", c.ClientIP())
			limit = 10
		}

		// 2. Tăng counter trong Redis
		// Incr: Tăng giá trị key lên 1. Nếu chưa có thì tạo mới = 1
		count, err := rdb.Incr(c, key).Result()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Rate limit error"})
			return
		}

		// 3. Nếu là lần đầu tiên (count == 1), đặt thời gian hết hạn là 1 giờ
		if count == 1 {
			rdb.Expire(c, key, 1*time.Hour)
		}

		// 4. Kiểm tra giới hạn
		if int(count) > limit {
			// Lấy thời gian còn lại để báo cho user
			ttl, _ := rdb.TTL(c, key).Result()
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Bạn đã vượt quá giới hạn upload. Vui lòng thử lại sau.",
				"retry_after": ttl.Seconds(),
			})
			c.Abort() // Chặn request tại đây
			return
		}

		// 5. Nếu chưa vượt quá, cho đi tiếp
		c.Next()
	}
}