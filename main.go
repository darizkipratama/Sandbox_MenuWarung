package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	models "menu_cli/model"
	"menu_cli/repository"
	"menu_cli/service"
)

func main() {
	// Membuka Koneksi Ke Database
	dsn := "root:@tcp(127.0.0.1:3306)/warung_db_gorm?charset=utf8mb4&parseTime=True&loc=Local"
	// Menjadikan db sebagai koneksi Utama ke Database
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	// Context -> Variabel tentang Koneksi dan property Lain
	sqlContext, err := db.DB()
	if err != nil {
		log.Fatal("Gagal Membuat SQL Context:", err)
	}
	// Memigrasi (Mapping) Model -> Tabel di dalam database
	if err := db.AutoMigrate(&models.Kategori{}, &models.MenuWarung{}, &models.TagMenu{}); err != nil {
		log.Fatal("Gagal melakukan automigrate:", err)
	}

	// Inisialisasi Repositori
	// Memasukkan Koneksi Database ke Layer Repository
	kategoriRepo := repository.NewKategoriRepository(db)
	menuWarungRepo := repository.NewMenuWarungRepository(db)
	tagMenuRepo := repository.NewTagMenuRepository(db)

	// Inisialisasi Service
	// Memasukkan Repository Yang sudah terhubung ke DB ke Service Layer
	kategoriService := service.NewKategoriService(kategoriRepo)
	menuService := service.NewMenuWarungService(menuWarungRepo)
	tagMenuService := service.NewTagMenuService(tagMenuRepo)

	// Input Data
	// 1. Kategori
	kategoriVariable1 := models.Kategori{
		Nama: "Makanan",
	}

	kategoriVariable2 := models.Kategori{
		Nama: "Minuman",
	}

	if err := kategoriService.Create(&kategoriVariable1); err != nil {
		log.Fatal("Gagal membuat kategori:", err)
	}
	if err := kategoriService.Create(&kategoriVariable2); err != nil {
		log.Fatal("Gagal membuat kategori:", err)
	}

	menuWarungVariable1 := models.MenuWarung{
		Nama:         "Nasi Goreng",
		Harga:        15000,
		Ketersediaan: true,
		KategoriID:   kategoriVariable1.ID,
	}

	if err := menuService.Create(&menuWarungVariable1); err != nil {
		log.Fatal("Gagal membuat menu warung:", err)
	}

	menuWarungVariable2 := models.MenuWarung{
		Nama:         "Es Teh Manis",
		Harga:        5000,
		Ketersediaan: true,
		KategoriID:   kategoriVariable2.ID,
	}

	if err := menuService.Create(&menuWarungVariable2); err != nil {
		log.Fatal("Gagal membuat menu warung:", err)
	}

	// Input TagMenu
	tagMenuVariable1 := models.TagMenu{
		Nama: "Best Seller",
	}
	if err := tagMenuService.Create(&tagMenuVariable1); err != nil {
		log.Fatal("Gagal membuat tag menu:", err)
	}
	tagMenuVariable2 := models.TagMenu{
		Nama: "Most Viral",
	}
	if err := tagMenuService.Create(&tagMenuVariable2); err != nil {
		log.Fatal("Gagal membuat tag menu:", err)
	}

	// Menambahkan TagMenu ke MenuWarung
	db.Model(&menuWarungVariable1).Association("TagMenuForeignKey").Append(&tagMenuVariable1)
	db.Model(&menuWarungVariable2).Association("TagMenuForeignKey").Append(&tagMenuVariable1, &tagMenuVariable2)

	// Query Data
	var kategori models.Kategori
	db.Preload("MenuWarungForeignKey").First(&kategori) // Preload digunakan untuk memuat data terkait (relasi) dari tabel MenuWarung yang memiliki foreign key KategoriID yang sesuai dengan kategori yang diambil. Dengan menggunakan Preload, kita dapat mengambil data kategori beserta semua menu warung yang terkait dengannya dalam satu query, sehingga mengurangi jumlah query ke database dan meningkatkan efisiensi pengambilan data.
	fmt.Println("Kategori:", kategori)

	var menuWarung models.MenuWarung
	db.Preload("TagMenuForeignKey").Preload("KategoriForeignKey").First(&menuWarung)
	fmt.Println("Menu Warung:", menuWarung)
	defer sqlContext.Close()

}
