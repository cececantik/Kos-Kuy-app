package controllers

import (
	"koskuy/config"
	"koskuy/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTransaksi(c *gin.Context) {
	var input models.Transaksi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	input.UserID = userID.(uint)

	result := config.DB.Create(&input)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaksi"})
		return
	}

	c.JSON(http.StatusCreated, input)
}

func GetTransaksis(c *gin.Context) {
	userID, _ := c.Get("userID")

	var transaksis []models.Transaksi
	config.DB.Where("user_id = ?", userID).Preload("Kategori").Find(&transaksis)

	c.JSON(http.StatusOK, transaksis)
}

func UpdateTransaksi(c *gin.Context) {
	userID, _ := c.Get("userID")

	var transaksi models.Transaksi
	if err := config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&transaksi).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi not found"})
		return
	}

	var input models.Transaksi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Model(&transaksi).Updates(input)
	c.JSON(http.StatusOK, transaksi)
}

func DeleteTransaksi(c *gin.Context) {
	userID, _ := c.Get("userID")

	var transaksi models.Transaksi
	if err := config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&transaksi).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi not found"})
		return
	}

	config.DB.Delete(&transaksi)
	c.JSON(http.StatusOK, gin.H{"message": "Transaksi deleted successfully"})
}
