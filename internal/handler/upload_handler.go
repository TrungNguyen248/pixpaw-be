package handler

import (
	"math"
	"net/http"
	"strconv"

	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/pkg/cloudinary"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SaveUploadReq struct {
	Url       string `json:"url" binding:"required"`
	PublicID  string `json:"public_id" binding:"required"`
	SessionID string `json:"session_id" binding:"required"` // Frontend gửi lên
}

type UploadHandler struct {
	cfg *config.Config
	uploadRepo repository.UploadRepository 
}

func NewUploadHandler(cfg *config.Config, uploadRepo repository.UploadRepository ) *UploadHandler {
	return &UploadHandler{cfg: cfg, uploadRepo: uploadRepo}
}

// GetUploadSignature trả về chữ ký để upload lên Cloudinary
func (h *UploadHandler) GetUploadSignature(c *gin.Context) {
	// Folder mặc định là "pixpaw/temp"
	folder := "pixpaw-design/temp"
	
	signature, timestamp := cloudinary.GenerateSignature(folder)

	c.JSON(http.StatusOK, gin.H{
		"signature":  signature,
		"timestamp":  timestamp,
		"api_key":    h.cfg.CloudinaryApiKey,
		"cloud_name": h.cfg.CloudinaryCloudName,
		"folder":     folder,
		"tags":       "temp",
	})
}

func (h *UploadHandler) SaveUploadInfo(c *gin.Context) {
	var req SaveUploadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	upload := &entity.UserUpload{
		SessionID: req.SessionID,
		PublicID:  req.PublicID,
		Url:       req.Url,
		IsUsed:    false,
	}
    
    // 1. Dùng c.Get thay vì c.MustGet để tránh panic
    if val, exists := c.Get("userID"); exists {
        // 2. Ép kiểu an toàn (Safe type assertion)
        if parsedID, ok := val.(uuid.UUID); ok {
            upload.UserID = parsedID
        }
    }

	if err := h.uploadRepo.Create(upload); err != nil {
		c.JSON(500, gin.H{"error": "Failed to save upload info"})
		return
	}

	c.JSON(200, gin.H{"message": "Saved successfully", "data": upload})
}

// 2. API: Lấy danh sách ảnh của User
func (h *UploadHandler) GetUserGallery(c *gin.Context) {
	sessionID := c.Query("session_id") // Lấy từ Query Params
	
	var userID uuid.UUID
    
    // 1. Dùng c.Get thay vì c.MustGet để tránh panic
    if val, exists := c.Get("userID"); exists {
        // 2. Ép kiểu an toàn (Safe type assertion)
        if parsedID, ok := val.(uuid.UUID); ok {
            userID = parsedID
        }
    }

	uploads, err := h.uploadRepo.GetGallery(userID, sessionID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch gallery"})
		return
	}

	c.JSON(200, gin.H{"data": uploads})
}

//admin
// GET /api/v1/admin/uploads
func (h *UploadHandler) AdminGetUploads(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20")) // List ảnh nên lấy nhiều hơn chút

	if page < 1 { page = 1 }
	if limit < 1 { limit = 20 }

	uploads, total, err := h.uploadRepo.GetUploadsForAdmin(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi lấy danh sách upload"})
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	c.JSON(http.StatusOK, gin.H{
		"data":        uploads,
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
	})
}

// POST /api/v1/admin/uploads/cleanup
func (h *UploadHandler) ForceCleanup(c *gin.Context) {
	// 1. Lấy danh sách ảnh rác từ DB
	uploads, err := h.uploadRepo.GetUnusedUploads()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi truy vấn database"})
		return
	}

	if len(uploads) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "Không có file rác nào để dọn dẹp"})
		return
	}

	var deletedIDs []uuid.UUID
	deletedCount := 0

	// 2. Duyệt và xóa trên Cloudinary
	for _, upload := range uploads {
		// Gọi hàm Helper vừa viết
		err := cloudinary.DeleteImage(upload.PublicID)
		if err == nil {
			// Nếu xóa trên Cloud thành công (hoặc file ko tồn tại) thì mới xóa DB
			deletedIDs = append(deletedIDs, upload.ID)
			deletedCount++
		} else {
			// Log lỗi nhưng không dừng luồng
			// logger.Error("Failed to delete image on Cloudinary", upload.PublicID)
		}
	}

	// 3. Xóa trong DB
	if len(deletedIDs) > 0 {
		if err := h.uploadRepo.DeleteUploads(deletedIDs); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi xóa record trong database"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Dọn dẹp thành công",
		"found_unused":  len(uploads),
		"deleted_files": deletedCount,
	})
}