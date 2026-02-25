package router

import (
	"github.com/TrungNguyen248/pixpaw-be/config"
	"github.com/TrungNguyen248/pixpaw-be/internal/handler"
	"github.com/TrungNguyen248/pixpaw-be/internal/middleware"
	"github.com/TrungNguyen248/pixpaw-be/internal/repository"
	"github.com/redis/go-redis/v9"

	"github.com/gin-gonic/gin"
)

func InitRouter(
	r *gin.Engine, 
	rdb *redis.Client,
	cfg *config.Config, 
	userRepo repository.UserRepository,
	authHandler *handler.AuthHandler, 
	catHandler *handler.CategoryHandler, 
	productHandler *handler.ProductHandler, 
	orderHandler *handler.OrderHandler, 
	voucherHandler *handler.VoucherHandler, 
	cartHandler *handler.CartHandler, 
	checkoutHandler *handler.CheckoutHandler, 
	uploadHandler *handler.UploadHandler,
	adminHandler *handler.AdminHandler,
	) {

	// 4. Định nghĩa Route Group
	api := r.Group("/api/v1")
	{
		// Public Routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected Routes (Ví dụ test)
		user := api.Group("/user")
		user.Use(middleware.AuthMiddleware(cfg, userRepo)) // Áp dụng bảo vệ
		{
			user.GET("/profile", func(c *gin.Context) {
				userID, _ := c.Get("userID")
				c.JSON(200, gin.H{"message": "Hello user", "id": userID})
			})
		}
		//categories
		categories := api.Group("/categories")
		{
			categories.GET("", catHandler.GetAll)	
		}
		//products
		products := api.Group("/products")
		{
			// Public API (Xem danh sách)
			products.GET("", productHandler.GetAll)
			products.GET("/:slug", productHandler.GetBySlug)
		}
		//orders
		orders := api.Group("/orders")
		orders.POST("", middleware.OptionalAuthMiddleware(cfg), orderHandler.Create)
       	orders.Use(middleware.AuthMiddleware(cfg, userRepo))
        {
            orders.GET("/my-orders", orderHandler.GetMyOrders)
        }
		//vouchers
		vouchers := api.Group("/vouchers")
		{
			// User check mã (Optional Auth để check xem user dùng chưa)
			vouchers.POST("/apply", middleware.OptionalAuthMiddleware(cfg), voucherHandler.Apply)
		}
		//cart
		cart := api.Group("/cart")
        cart.Use(middleware.AuthMiddleware(cfg, userRepo))
        {
            cart.GET("", cartHandler.GetCart)
            cart.POST("/add", cartHandler.AddToCart)
            cart.PUT("/items/:id", cartHandler.UpdateItem)
            cart.DELETE("/items/:id", cartHandler.RemoveItem)
        }
		//checkout
		checkout := api.Group("/checkout")
		checkout.Use(middleware.OptionalAuthMiddleware(cfg))
        {
            checkout.POST("/init", checkoutHandler.InitSession)
            checkout.GET("/session/:id", checkoutHandler.GetSession)
        }
		//upload
		upload := api.Group("/upload")
		upload.Use(middleware.OptionalAuthMiddleware(cfg)) 
		{
			upload.POST("/save", uploadHandler.SaveUploadInfo)
			upload.GET("/gallery",uploadHandler.GetUserGallery)
		}
		// upload.GET("/gallery",middleware.AuthMiddleware(cfg) , uploadHandler.GetUserGallery)
        // Áp dụng Rate Limit Middleware cho route này
        upload.Use(middleware.UploadRateLimiter(rdb))
        {
            // GET /api/v1/upload/signature
            upload.GET("/signature", uploadHandler.GetUploadSignature)
        }

		// ==========================================
        //  ADMIN ROUTES GROUP
        // ==========================================

		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(cfg, userRepo), middleware.AdminOnlyMiddleware())
		{	
			stats := admin.Group("/stats")
			{
				stats.GET("/dashboard", adminHandler.GetDashboardStats)
				stats.GET("/revenue", adminHandler.GetRevenueChart)
			}
			
            // 2. Orders Management
            orderAD := admin.Group("/orders")
			{
				orderAD.GET("", orderHandler.AdminGetOrders)       // List + Filter
				orderAD.GET("/:id", orderHandler.AdminGetDetail)   // Detail + Design Data
				orderAD.PUT("/:id/status", orderHandler.UpdateStatus) // Existing
			}
            
			//Categories
			cateAD := categories.Group("/categories")
			{
				cateAD.POST("", catHandler.Create)
				cateAD.PUT("/:id", catHandler.Update)
				cateAD.DELETE("/:id", catHandler.Delete)
			}
            // 3. Products Management (Reuse existing handlers but explicit for admin)
            productAD := admin.Group("/products")
			{
				productAD.GET("/:id", productHandler.GetById)
				productAD.POST("", productHandler.Create)
				productAD.PUT("/:id", productHandler.Update) 
				productAD.DELETE("/:id", productHandler.Delete) 
				//variant
				productAD.PUT("/variants/:id", productHandler.UpdateVariant)
				productAD.DELETE("/variants/:id", productHandler.DeleteVariant) 
			}

            // 4. Users Management
			userAD := admin.Group("/users")
			{
				userAD.GET("", authHandler.AdminGetUsers)
				userAD.GET("/:id", authHandler.AdminGetUserDetail)
				userAD.PUT("/:id", authHandler.AdminUpdateStatusUser)
			}
            
            // 5. Uploads & Cleanup
			uploadAD := admin.Group("uploads")
			{
				uploadAD.GET("", uploadHandler.AdminGetUploads)
				uploadAD.POST("/cleanup", uploadHandler.ForceCleanup) // API chạy dọn rác ngay lập tức
			}

            // 6. Assets (Sticker Library) - Nếu bạn làm tính năng này
            // admin.POST("/assets", assetHandler.UploadAsset)
            // admin.DELETE("/assets/:id", assetHandler.DeleteAsset)
            
            // 7. Vouchers
			voucherAD := admin.Group("/vouchers")
			{
				voucherAD.GET("", voucherHandler.GetAll)
				voucherAD.POST("", voucherHandler.Create)
				voucherAD.PUT("/:id", voucherHandler.Update)
				voucherAD.DELETE("/:id", voucherHandler.Delete)
			}
			
             
		}
	}
}