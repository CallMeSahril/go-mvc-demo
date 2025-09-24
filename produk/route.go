package produk

import "github.com/gin-gonic/gin"

func ProdukRoutes(r *gin.Engine) {
	r.POST("/produk", CreateProduk)
	r.GET("/produk", GetProduks)
	r.GET("/produk/:id", GetProduk)
	r.PUT("/produk/:id", UpdateProduk)
	r.DELETE("/produk/:id", DeleteProduk)
}
