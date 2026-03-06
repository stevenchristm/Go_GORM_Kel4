package Controllers

import (
	"LA/Koneksi"
	models "LA/Models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// --- USER ---
func CreateUser(ctx *gin.Context) {
	var user models.User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Koneksi.DB.Create(&user)
	ctx.JSON(http.StatusOK, user)
}

func GetUser(ctx *gin.Context) {
	var users []models.User
	Koneksi.DB.Preload("Lahans").Preload("Reminders").Find(&users)
	ctx.JSON(http.StatusOK, gin.H{"data": users})
}

// --- LAHAN ---
func CreateLahan(ctx *gin.Context) {
	var lahan models.Lahan
	if err := ctx.ShouldBindJSON(&lahan); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Koneksi.DB.Create(&lahan)
	ctx.JSON(http.StatusOK, lahan)
}

// --- TANAMAN ---
func CreateTanaman(ctx *gin.Context) {
	var tanaman models.Tanaman
	if err := ctx.ShouldBindJSON(&tanaman); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Koneksi.DB.Create(&tanaman)
	ctx.JSON(http.StatusOK, tanaman)
}

// --- OPTIMASI ---
func CreateOptimasi(ctx *gin.Context) {
	var optimasi models.HasilOptimasi
	if err := ctx.ShouldBindJSON(&optimasi); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Koneksi.DB.Create(&optimasi)
	ctx.JSON(http.StatusOK, optimasi)
}

// --- REMINDER ---
func CreateReminder(ctx *gin.Context) {
	var reminder models.Reminder
	if err := ctx.ShouldBindJSON(&reminder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Koneksi.DB.Create(&reminder)
	ctx.JSON(http.StatusOK, reminder)
}
