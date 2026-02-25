package worker

import (
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/pkg/logger"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Struct này giữ các dependency cần thiết cho worker
type WorkerManager struct {
	voucherRepo repository.VoucherRepository
    // Sau này có thêm emailRepo, orderRepo thì thêm vào đây
}

func NewWorkerManager(vRepo repository.VoucherRepository) *WorkerManager {
	return &WorkerManager{
		voucherRepo: vRepo,
	}
}

// Hàm Start để chạy worker
func (w *WorkerManager) Start() {
	c := cron.New()

	// Đăng ký Job: Chạy 00:00 ngày 1 hàng tháng
	_, err := c.AddFunc("0 0 1 * *", func() {
		// Gọi hàm logic từ file voucher_job.go
		GenerateMonthlyVouchers(w.voucherRepo)
	})

	if err != nil {
		logger.Log.Fatal("Lỗi khởi tạo Cron", zap.Error(err))
	}

	c.Start()
	logger.Log.Info("Worker đã khởi động thành công!")
	
	// Giữ tiến trình không bị tắt
	select {}
}