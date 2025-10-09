package controllers

import (
	"koskuy/config"
	"koskuy/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateKategori(c *gin.Context) {
	var input models.Kategori
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := config.DB.Create(&input)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create kategori"})
		return
	}

	c.JSON(http.StatusCreated, input)
}

func GetKategoris(c *gin.Context) {
	var kategoris []models.Kategori
	config.DB.Find(&kategoris)
	c.JSON(http.StatusOK, kategoris)
}

func UpdateKategori(c *gin.Context) {
	var kategori models.Kategori
	if err := config.DB.Where("id = ?", c.Param("id")).First(&kategori).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kategori not found"})
		return
	}

	var input models.Kategori
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Model(&kategori).Updates(input)
	c.JSON(http.StatusOK, kategori)
}

func DeleteKategori(c *gin.Context) {
	var kategori models.Kategori
	if err := config.DB.Where("id = ?", c.Param("id")).First(&kategori).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kategori not found"})
		return
	}

	config.DB.Delete(&kategori)
	c.JSON(http.StatusOK, gin.H{"message": "Kategori deleted successfully"})
}
