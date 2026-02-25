package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response cấu trúc trả về mặc định
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`  // Dữ liệu chính (ẩn nếu null)
	Error   interface{} `json:"error,omitempty"` // Chi tiết lỗi (ẩn nếu null)
}

// 1. Phản hồi thành công (Success)
// Ví dụ: response.Success(c, 200, "Lấy dữ liệu thành công", data)
func Success(c *gin.Context, httpCode int, message string, data interface{}) {
	c.JSON(httpCode, Response{
		Code:    httpCode,
		Message: message,
		Data:    data,
	})
}

// 2. Phản hồi lỗi (Error)
// Ví dụ: response.Error(c, 400, "Dữ liệu không hợp lệ", err.Error())
func Error(c *gin.Context, httpCode int, message string, errDetail interface{}) {
	c.AbortWithStatusJSON(httpCode, Response{
		Code:    httpCode,
		Message: message,
		Error:   errDetail,
	})
}

// 3. Phản hồi phân trang (Paging)
// Dùng cho danh sách sản phẩm sau này
type Paging struct {
	Page      int   `json:"page"`
	Limit     int   `json:"limit"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

type PagingResponseData struct {
	Items  interface{} `json:"items"`
	Paging Paging      `json:"paging"`
}

func SuccessPaging(c *gin.Context, items interface{}, page, limit int, total int64) {
	if limit <= 0 {
		limit = 10 // Giá trị mặc định an toàn
	}
	if page <= 0 {
		page = 1
	}
	totalPage := int(total) / limit
	if int(total)%limit != 0 {
		totalPage++
	}

	pagingData := PagingResponseData{
		Items: items,
		Paging: Paging{
			Page:      page,
			Limit:     limit,
			Total:     total,
			TotalPage: totalPage,
		},
	}

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "Success",
		Data:    pagingData,
	})
}