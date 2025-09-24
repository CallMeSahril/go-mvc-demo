package routes

import (
	"go-mvc-demo/produk"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	// route produk
	produk.ProdukRoutes(r)

	return r
}
