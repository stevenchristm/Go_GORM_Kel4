package Koneksi

import (
	models "LA/Models"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func KoneksiDatabase() {
	dsn := "root:@tcp(127.0.0.1:3306)/golang_gorm?charset=utf8mb4&parseTime=True&loc=Local"
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Gagal terkoneksi ke database!")
	}

	fmt.Println("Koneksi Database Berhasil!")

	// Migrasi semua tabel baru sesuai ERD
	database.AutoMigrate(
		&models.User{},
		&models.Lahan{},
		&models.Tanaman{},
		&models.HasilOptimasi{},
		&models.Reminder{},
	)

	DB = database
}
