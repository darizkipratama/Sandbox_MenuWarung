package models

type MenuWarung struct {
	ID           int     `gorm:"primaryKey;autoIncrement"`
	Nama         string  `gorm:"type:varchar(100);not null"`
	Harga        float64 `gorm:"type:decimal(10,2);not null"`
	Ketersediaan bool    `gorm:"not null"`
	// Setiap ManuWarung Harus Memiliki Satu Kategori
	// MenuWarung 1:1 Kategori
	KategoriID         int      `gorm:"not null"`
	KategoriForeignKey Kategori `gorm:"foreignKey:KategoriID"`
	// Setiap Menu Mempunyai Banyak Tag : Best Buy, Best Seller, Most Viral, dll
	// MenuWarung N:N TagMenu

	// Slice Pointer dan Slice Value
	// Slice Pointer : menggunakan pointer, efisien, tidak boleh null
	// Slice Value : menggunakan value, tidak efisien, boleh null
	TagMenuForeignKey []TagMenu `gorm:"many2many:menu_tag;"`
}
