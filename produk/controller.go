package produk

import (
	"net/http"

	"go-mvc-demo/config"

	"github.com/gin-gonic/gin"
)

// CreateProduk godoc
// @Summary Tambah produk baru
// @Description Membuat produk baru
// @Tags Produk
// @Accept  json
// @Produce  json
// @Param produk body Produk true "Data Produk"
// @Success 200 {object} Produk
// @Failure 400 {object} map[string]string
// @Router /produk [post]
func CreateProduk(c *gin.Context) {
	var produk Produk
	if err := c.ShouldBindJSON(&produk); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&produk)
	c.JSON(http.StatusOK, produk)
}

// GetProduks godoc
// @Summary Ambil semua produk
// @Description Menampilkan semua produk yang ada di database
// @Tags Produk
// @Produce  json
// @Success 200 {array} Produk
// @Router /produk [get]
func GetProduks(c *gin.Context) {
	var produks []Produk
	config.DB.Find(&produks)
	c.JSON(http.StatusOK, produks)
}

// GetProduk godoc
// @Summary Ambil produk berdasarkan ID
// @Description Menampilkan detail produk berdasarkan ID
// @Tags Produk
// @Produce  json
// @Param id path int true "ID Produk"
// @Success 200 {object} Produk
// @Failure 404 {object} map[string]string
// @Router /produk/{id} [get]
func GetProduk(c *gin.Context) {
	id := c.Param("id")
	var produk Produk
	if err := config.DB.First(&produk, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, produk)
}

// UpdateProduk godoc
// @Summary Update produk
// @Description Mengupdate data produk berdasarkan ID
// @Tags Produk
// @Accept  json
// @Produce  json
// @Param id path int true "ID Produk"
// @Param produk body Produk true "Data Produk Baru"
// @Success 200 {object} Produk
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /produk/{id} [put]
func UpdateProduk(c *gin.Context) {
	id := c.Param("id")
	var produk Produk
	if err := config.DB.First(&produk, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	var input Produk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	produk.Nama = input.Nama
	produk.Harga = input.Harga
	produk.Stok = input.Stok

	config.DB.Save(&produk)
	c.JSON(http.StatusOK, produk)
}

// DeleteProduk godoc
// @Summary Hapus produk
// @Description Menghapus produk berdasarkan ID
// @Tags Produk
// @Produce  json
// @Param id path int true "ID Produk"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /produk/{id} [delete]
func DeleteProduk(c *gin.Context) {
	id := c.Param("id")
	var produk Produk
	if err := config.DB.First(&produk, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}
	config.DB.Delete(&produk)
	c.JSON(http.StatusOK, gin.H{"message": "Produk berhasil dihapus"})
}
