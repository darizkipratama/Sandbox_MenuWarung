package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"menu_cli/handlers"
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

	// Inisialisasi Handler
	kategoriHandler := handlers.NewKategoriHandler(kategoriService)
	menuHandler := handlers.NewMenuHandler(menuService)
	tagMenuHandler := handlers.NewTagMenuHandler(tagMenuService)

	app := fiber.New()
	handlers.RegisterRoutes(app, menuHandler, kategoriHandler, tagMenuHandler)

	log.Fatal(app.Listen(":8080"))
}
