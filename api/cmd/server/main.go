package main

import (
	"log"

	"local-market/internal/config"
	"local-market/internal/database"
	"local-market/internal/handlers"
	"local-market/internal/middleware"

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

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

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
	router.GET("/products", handlers.ListProductsHandler(pool))
	router.GET("/products/:id", handlers.GetProductHandler(pool))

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
			seller.GET("/products", handlers.ListMyProductsHandler(pool))
			seller.POST("/products", handlers.CreateProductHandler(pool))
			seller.GET("/products/:id", handlers.GetMyProductHandler(pool))
			seller.PUT("/products/:id", handlers.UpdateMyProductHandler(pool))
			seller.DELETE("/products/:id", handlers.DeleteMyProductHandler(pool))
		}
	}

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
