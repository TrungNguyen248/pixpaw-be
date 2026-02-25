package worker

import (
	"fmt"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/pkg/logger"
	"go.uber.org/zap"
)

// Job này cần VoucherRepo để tương tác DB
func GenerateMonthlyVouchers(repo repository.VoucherRepository) {
	logger.Log.Info("CronJob: Bắt đầu tạo voucher tháng mới...")

	month := time.Now().Month().String() // Ví dụ: "February"

	// 1. Logic tạo Voucher Gold
	goldCode := fmt.Sprintf("GOLD-%s", month)
	err := repo.Create(&entity.Voucher{
		Code:        goldCode,
		Type:        entity.DiscountPercent,
		Value:       20,
		MinTier:     entity.TierGold,
		UsageLimit:  1000,
		StartDate:   time.Now(),
		EndDate:     time.Now().AddDate(0, 1, 0),
	})
	if err != nil {
		logger.Log.Error("Lỗi tạo Gold Voucher", zap.Error(err))
	} else {
		logger.Log.Info("Đã tạo voucher: " + goldCode)
	}

	// 2. Logic tạo Voucher Silver (Tương tự...)
    // ...
}