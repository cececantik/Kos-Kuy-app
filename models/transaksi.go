package models

import (
	"time"
)

type Transaksi struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	User        User      `gorm:"foreignKey:UserID" json:"-"`
	KategoriID  uint      `gorm:"not null" json:"kategori_id"`
	Kategori    Kategori  `gorm:"foreignKey:KategoriID" json:"kategori"`
	Jumlah      float64   `gorm:"not null" json:"jumlah"`
	Tipe        string    `gorm:"not null" json:"tipe"` // pemasukan atau pengeluaran
	Deskripsi   string    `json:"deskripsi"`
	Tanggal     time.Time `gorm:"not null" json:"tanggal"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
