package main

import (
	"LA/Controllers"
	"LA/Koneksi"

	"github.com/gin-gonic/gin"
)

func main() {
	Koneksi.KoneksiDatabase()

	r := gin.Default()

	r.GET("/user", Controllers.GetUser)
	r.POST("/user", Controllers.CreateUser)
	r.POST("/lahan", Controllers.CreateLahan)
	r.POST("/tanaman", Controllers.CreateTanaman)
	r.POST("/optimasi", Controllers.CreateOptimasi)
	r.POST("/reminder", Controllers.CreateReminder)

	r.Run(":8080")
}
