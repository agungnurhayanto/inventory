package main

import (
	"fmt"
	"log"

	"inventory/config"
	"inventory/internal/brand"
	"inventory/internal/category"
	"inventory/internal/product"
	"inventory/internal/unit"

	"github.com/gin-gonic/gin"
)

func main() {

	// Pemanggilan Config
	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal("Config error:", err)
	}

	// Pemanggilan Database
	pool, err := config.NewPostgresPool(cfg)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	defer pool.Close()

	fmt.Println("PostgreSQL Connected Successfully!")

	categoryRepo := category.NewRepository(pool)
	categoryService := category.NewService(categoryRepo)
	categoryHandler := category.NewHandler(categoryService)

	brandRepo := brand.NewRepository(pool)
	brandService := brand.NewService(brandRepo)
	brandHandler := brand.NewHandler(brandService)

	unitRepo := unit.NewRepository(pool)
	unitService := unit.NewService(unitRepo)
	unitHandler := unit.NewHandler(unitService)

	productRepo := product.NewRepository(pool)
	productService := product.NewService(productRepo)
	productHandler := product.NewHandler(productService)

	// ROUTER
	router := gin.Default()

	// HEALTH
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// CATEGORY ROUTES
	router.GET("/categories", categoryHandler.GetAll)
	router.POST("/categories", categoryHandler.Create)
	router.PUT("/categories/:id", categoryHandler.Update)
	router.GET("/categories/:id", categoryHandler.GetByID)
	router.DELETE("/categories/:id", categoryHandler.Delete)

	// BRAND ROUTES
	router.GET("/brands", brandHandler.GetAll)
	router.POST("/brands", brandHandler.Create)
	router.GET("/brands/:id", brandHandler.GetByID)
	router.PUT("/brands/:id", brandHandler.Update)
	router.DELETE("/brands/:id", brandHandler.Delete)

	// BRAND ROUTES
	router.GET("/units", unitHandler.GetAll)
	router.POST("/units", unitHandler.Create)
	router.GET("/units/:id", unitHandler.GetById)
	router.PUT("/units/:id", unitHandler.Update)
	router.DELETE("/units/:id", unitHandler.Delete)

	// PRODUCT ROUTES
	router.GET("/products", productHandler.GetAll)
	router.POST("/products", productHandler.Create)
	router.GET("/products/:id", productHandler.GetByID)
	router.PUT("/products/:id", productHandler.Update)
	router.DELETE("/products/:id", productHandler.Delete)

	// RUN SERVER
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Server error:", err)
	}

}
