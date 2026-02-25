package cloudinary

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

var (
	Cld       *cloudinary.Cloudinary
	apiSecret string
)

func Init(cfg *config.Config) {
	var err error
	apiSecret = cfg.CloudinaryApiSecret

	Cld, err = cloudinary.NewFromParams(cfg.CloudinaryCloudName, cfg.CloudinaryApiKey, cfg.CloudinaryApiSecret)
	if err != nil {
		panic("Failed to init Cloudinary: " + err.Error())
	}
}

func GenerateSignature(folder string) (string, int64) {
	timestamp := time.Now().Unix()

	// [FIX] Sử dụng url.Values thay vì map[string]interface{}
	params := url.Values{}
	params.Set("timestamp", strconv.FormatInt(timestamp, 10)) // Phải chuyển int64 sang string
	params.Set("folder", folder)
	params.Set("tags", "temp")

	// Hàm này giờ sẽ nhận đúng kiểu url.Values
	signature, _ := api.SignParameters(params, apiSecret)

	return signature, timestamp
}

func DeleteImage(publicID string) error {
	ctx := context.Background()
	_, err := Cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: publicID,
	})
	return err
}