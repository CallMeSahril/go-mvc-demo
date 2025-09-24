package main

import (
	"go-mvc-demo/config"
	"go-mvc-demo/produk"
	"go-mvc-demo/routes"

	// swagger
	_ "go-mvc-demo/docs" // harus import docs agar swagger UI bisa membaca

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title API Demo dengan Swagger
// @version 1.0
// @description Ini adalah contoh API Golang dengan Swagger dan Gin.
// @host localhost:8080
// @BasePath /
func main() {
	config.ConnectDatabase()
	config.DB.AutoMigrate(&produk.Produk{})

	r := routes.SetupRoutes()

	// endpoint swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")
}
