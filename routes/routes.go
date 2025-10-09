package routes

import (
	"koskuy/controllers"
	"koskuy/middlewares"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Use CORS middleware
	r.Use(cors.Default())

	api := r.Group("/api")
	{
		// Public routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		// Protected routes
		authorized := api.Group("/")
		authorized.Use(middlewares.AuthMiddleware())
		{
			// Kategori routes
			kategori := authorized.Group("/kategori")
			{
				kategori.POST("/", controllers.CreateKategori)
				kategori.GET("/", controllers.GetKategoris)
				kategori.PUT("/:id", controllers.UpdateKategori)
				kategori.DELETE("/:id", controllers.DeleteKategori)
			}

			// Transaksi routes
			transaksi := authorized.Group("/transaksi")
			{
				transaksi.POST("/", controllers.CreateTransaksi)
				transaksi.GET("/", controllers.GetTransaksis)
				transaksi.PUT("/:id", controllers.UpdateTransaksi)
				transaksi.DELETE("/:id", controllers.DeleteTransaksi)
			}

			// Laporan routes
			laporan := authorized.Group("/laporan")
			{
				laporan.GET("/ringkas", controllers.GetLaporanRingkas)
				laporan.GET("/bulanan", controllers.GetLaporanBulanan) // /api/laporan/bulanan?bulan=1&tahun=2024
			}
		}
	}

	return r
}
