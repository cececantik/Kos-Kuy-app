package controllers

import (
	"koskuy/config"
	"koskuy/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetLaporanRingkas(c *gin.Context) {
	userID, _ := c.Get("userID")

	var totalPemasukan, totalPengeluaran float64

	config.DB.Model(&models.Transaksi{}).Where("user_id = ? AND tipe = ?", userID, "pemasukan").Select("sum(jumlah)").Row().Scan(&totalPemasukan)
	config.DB.Model(&models.Transaksi{}).Where("user_id = ? AND tipe = ?", userID, "pengeluaran").Select("sum(jumlah)").Row().Scan(&totalPengeluaran)

	c.JSON(http.StatusOK, gin.H{
		"total_pemasukan":   totalPemasukan,
		"total_pengeluaran": totalPengeluaran,
		"saldo_akhir":       totalPemasukan - totalPengeluaran,
	})
}

func GetLaporanBulanan(c *gin.Context) {
	userID, _ := c.Get("userID")

	bulan, err := strconv.Atoi(c.Query("bulan"))
	if err != nil || bulan < 1 || bulan > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query 'bulan' tidak valid"})
		return
	}

	tahun, err := strconv.Atoi(c.Query("tahun"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query 'tahun' tidak valid"})
		return
	}

	var totalPemasukan, totalPengeluaran float64

	startDate := time.Date(tahun, time.Month(bulan), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	config.DB.Model(&models.Transaksi{}).Where("user_id = ? AND tipe = ? AND tanggal >= ? AND tanggal < ?", userID, "pemasukan", startDate, endDate).Select("sum(jumlah)").Row().Scan(&totalPemasukan)
	config.DB.Model(&models.Transaksi{}).Where("user_id = ? AND tipe = ? AND tanggal >= ? AND tanggal < ?", userID, "pengeluaran", startDate, endDate).Select("sum(jumlah)").Row().Scan(&totalPengeluaran)

	c.JSON(http.StatusOK, gin.H{
		"bulan":             time.Month(bulan).String(),
		"tahun":             tahun,
		"total_pemasukan":   totalPemasukan,
		"total_pengeluaran": totalPengeluaran,
	})
}
