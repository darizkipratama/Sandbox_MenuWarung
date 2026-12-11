package models

type Kategori struct {
	ID   int    `gorm:"primaryKey;autoIncrement"`
	Nama string `gorm:"type:varchar(100);not null"`
	// Setiap Kategori Harus Memiliki Banyak MenuWarung
	// Kategori 1:N MenuWarung
	MenuWarungForeignKey []MenuWarung `gorm:"foreignKey:KategoriID"`
}
