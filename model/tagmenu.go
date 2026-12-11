package models

type TagMenu struct {
	ID   int    `gorm:"primaryKey;autoIncrement"`
	Nama string `gorm:"type:varchar(100);not null"`
	// Setiap Tag Harus Memiliki Banyak MenuWarung
	// Tag 1:N MenuWarung
	MenuWarungForeignKey []MenuWarung `gorm:"many2many:menu_tag"`
}
