package main

import (
	"flag"
	"log"

	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/TrungNguyen248/pixpaw-be/internal/handler"
	"github.com/TrungNguyen248/pixpaw-be/internal/middleware"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/TrungNguyen248/pixpaw-be/internal/router"
	"github.com/TrungNguyen248/pixpaw-be/internal/service"
	"github.com/TrungNguyen248/pixpaw-be/internal/worker"
	"github.com/TrungNguyen248/pixpaw-be/pkg/cloudinary"
	"github.com/TrungNguyen248/pixpaw-be/pkg/logger"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

func main() {
	mode := flag.String("mode", "api", "api | worker")
	flag.Parse()

	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Init Logger
	logger.InitLogger(cfg.Mode)
	defer logger.Log.Sync() // Flush log buffer khi tắt app

	// 3. Connect DB & Redis
	db := config.ConnectDatabase(cfg)
	rdb := config.ConnectRedis(cfg)

	cloudinary.Init(cfg)

	err = db.AutoMigrate(
		&entity.User{},
		&entity.Category{},
		&entity.Product{},
		&entity.ProductVariant{},
		&entity.Order{},
		&entity.OrderItem{},
		&entity.Voucher{},
		&entity.UserVoucher{},
		&entity.Cart{},
		&entity.CartItem{},
		&entity.UserUpload{},
	)
	if err != nil {
		logger.Log.Fatal("Database migration failed", zap.Error(err))
	}
	logger.Log.Info("Database migration successful")



		// 1. Khởi tạo Repository
	userRepo := repository.NewUserRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	voucherRepo := repository.NewVoucherRepository(db)
	cartRepo := repository.NewCartRepository(db)
	checkoutRepo := repository.NewCheckoutRepository(rdb)
	uploadRepo := repository.NewUploadRepository(db)
	adminRepo := repository.NewAdminRepository(db)

	// 2. Khởi tạo Service
	authService := service.NewAuthService(userRepo, cfg)
	catService := service.NewCategoryService(catRepo)
	productService := service.NewProductService(productRepo)
	voucherService := service.NewVoucherService(voucherRepo, userRepo)
	orderService := service.NewOrderService(orderRepo, productRepo, voucherRepo, voucherService, userRepo)
	cartService := service.NewCartService(cartRepo, productRepo)
	checkoutService := service.NewCheckoutService(checkoutRepo, productRepo)
	adminService := service.NewAdminService(adminRepo)

	// 3. Khởi tạo Handler
	authHandler := handler.NewAuthHandler(authService)
	catHandler := handler.NewCategoryHandler(catService)
	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)
	voucherHandler := handler.NewVoucherHandler(voucherService)
	cartHandler := handler.NewCartHandler(cartService)
	checkoutHandler := handler.NewCheckoutHandler(checkoutService)
	uploadHandler := handler.NewUploadHandler(cfg, uploadRepo)
	adminHandler := handler.NewAdminHandler(adminService)

	switch *mode {
	case "api":
		startAPIServer(cfg, rdb,userRepo, authHandler, catHandler, productHandler, orderHandler, voucherHandler, cartHandler, checkoutHandler, uploadHandler, adminHandler)
	case "worker":
		w := worker.NewWorkerManager(voucherRepo)
        w.Start()
	default:
		logger.Log.Fatal("Invalid mode. Use -mode=api or -mode=worker")
	}
}

func startAPIServer(

	cfg *config.Config,
	rdb *redis.Client,
	userRepo repository.UserRepository,
	authH *handler.AuthHandler,
	catH *handler.CategoryHandler,
	prodH *handler.ProductHandler,
	ordH *handler.OrderHandler,
	vouchH *handler.VoucherHandler,
	cartH *handler.CartHandler,
	checkoutH *handler.CheckoutHandler,
	uploadH *handler.UploadHandler,
	adminH *handler.AdminHandler,
) {
	logger.Log.Info("Starting API Server...")

	if cfg.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()

	r.Use(middleware.ZapLogger())
	r.Use(gin.Recovery())
	r.Use(middleware.CorsMiddleware(cfg))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Gọi hàm InitRouter mới (đã sửa ở Bước 1)
	router.InitRouter(r, rdb, cfg, userRepo, authH, catH, prodH, ordH, vouchH, cartH, checkoutH, uploadH, adminH)

	if err := r.Run(":" + cfg.Port); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}