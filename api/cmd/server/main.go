package main

import (
	"log"
	"time"

	"local-market/internal/config"
	"local-market/internal/database"
	"local-market/internal/handlers"
	"local-market/internal/middleware"
	"local-market/internal/storage"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	defer pool.Close()

	store := storage.New(storage.Config{
		Endpoint:       cfg.S3Endpoint,
		PublicEndpoint: cfg.S3PublicEndpoint,
		Region:         cfg.S3Region,
		AccessKey:      cfg.S3AccessKey,
		SecretKey:      cfg.S3SecretKey,
		Bucket:         cfg.S3Bucket,
		PublicBaseURL:  cfg.S3PublicBaseURL,
	})

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatal("Failed to set trusted proxies:", err)
	}

	//? Home Route
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "Local Market API is running",
			"status":  "success",
		})
	})

	//? Auth Routes
	router.POST("/auth/register", handlers.RegisterHandler(pool))
	router.POST("/auth/login", handlers.LoginHandler(pool, cfg))

	//? Public Seller Routes
	router.GET("/sellers", handlers.ListSellersHandler(pool))
	router.GET("/sellers/:slug", handlers.GetSellerBySlugHandler(pool))

	//? Public Catalog Routes
	router.GET("/categories", handlers.ListCategoriesHandler(pool))
	router.GET("/products", handlers.ListProductsHandler(pool, store))
	router.GET("/products/:id", handlers.GetProductHandler(pool, store))

	//? Authenticated Routes (any logged-in user)
	authed := router.Group("")
	authed.Use(middleware.AuthMiddleware(cfg))
	{
		authed.GET("/me", handlers.MeHandler(pool))
		authed.POST("/sellers", handlers.CreateSellerHandler(pool))

		//? Seller-only Routes
		seller := authed.Group("/sellers/me")
		seller.Use(middleware.RequireSeller(pool))
		{
			seller.GET("", handlers.GetMySellerHandler())
			seller.PUT("", handlers.UpdateMySellerHandler(pool))

			//? Seller Products
			seller.GET("/products", handlers.ListMyProductsHandler(pool, store))
			seller.POST("/products", handlers.CreateProductHandler(pool))
			seller.GET("/products/:id", handlers.GetMyProductHandler(pool, store))
			seller.PUT("/products/:id", handlers.UpdateMyProductHandler(pool))
			seller.DELETE("/products/:id", handlers.DeleteMyProductHandler(pool, store))

			//? Product Images
			seller.POST("/products/:id/images/presign", handlers.PresignImageHandler(pool, store))
			seller.POST("/products/:id/images", handlers.ConfirmImageHandler(pool, store))
			seller.DELETE("/products/:id/images/:imageId", handlers.DeleteImageHandler(pool, store))
		}
	}

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
