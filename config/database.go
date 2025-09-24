package config

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// user:password@tcp(host:port)/dbname?...
	// karena root tanpa password, cukup tulis root:@
	dsn := "root:@tcp(127.0.0.1:3306)/go_mvc_demo?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi database:", err)
	}

	DB = database
}
