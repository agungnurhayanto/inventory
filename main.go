package main

import (
	"fmt"
	"log"

	"inventory/config"
	"inventory/internal/brand"
	"inventory/internal/category"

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

	router.GET("/brands", brandHandler.GetAll)
	router.POST("/brands", brandHandler.Create)
	router.GET("/brands/:id", brandHandler.GetByID)
	router.PUT("/brands/:id", brandHandler.Update)
	router.DELETE("/brands/:id", brandHandler.Delete)

	// RUN SERVER
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Server error:", err)
	}

}
