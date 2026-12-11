package repository

import (
	"fmt"
	"strings"

	models "menu_cli/model"

	"gorm.io/gorm"
)

// 1. Tentukan Structure Repository dengan property *gorm.DB
// Best Practice : [model]+Repository
type KategoriRepository struct {
	db *gorm.DB
}

type KategoriFilter struct {
	Nama     string
	Page     int
	PageSize int
}

// 2. Membuat Fungsi untuk inisialisasi / Mengisikan Koneksi ke Database
// Best Practice : New+[Model]+Repository
// Inisialisasi repository dengan mengisikan koneksi database
func NewKategoriRepository(db *gorm.DB) *KategoriRepository {
	return &KategoriRepository{db: db}
}

// Kumpulan Method C-R-U-D
func (r *KategoriRepository) Create(kategori *models.Kategori) error {
	// fungsi dari GORM untuk Create Data
	if err := r.db.Create(kategori).Error; err != nil {
		return fmt.Errorf("create kategori: %w", err)
	}
	return nil
}

func (r *KategoriRepository) GetAll() ([]models.Kategori, error) {
	var kategoris []models.Kategori
	// fungsi dari GORM untuk Membaca (SELECT *) data tanpa ada filter
	if err := r.db.Find(&kategoris).Error; err != nil {
		return nil, fmt.Errorf("get all kategori: %w", err)
	}
	return kategoris, nil
}

// Membuat Query Left JOIN
func (r *KategoriRepository) GetByID(id int) (*models.Kategori, error) {
	var kategori models.Kategori
	if err := r.db.First(&kategori, id).Error; err != nil {
		return nil, fmt.Errorf("get kategori by ID %d: %w", id, err)
	}
	return &kategori, nil
}

func (r *KategoriRepository) GetFiltered(filter KategoriFilter) ([]models.Kategori, error) {
	if filter.Page < 0 || filter.PageSize < 0 {
		return nil, fmt.Errorf("page and page size must not be negative")
	}

	// Fungsi Gorm
	query := r.db.Model(&models.Kategori{})
	if nama := strings.TrimSpace(filter.Nama); nama != "" {
		query = query.Where("nama LIKE ?", "%"+nama+"%")
	}
	if filter.PageSize > 0 {
		page := filter.Page
		if page == 0 {
			page = 1
		}
		query = query.Offset((page - 1) * filter.PageSize).Limit(filter.PageSize)
	}

	var kategoris []models.Kategori
	// Fungsi GORM
	if err := query.Find(&kategoris).Error; err != nil {
		return nil, fmt.Errorf("get filtered kategori: %w", err)
	}
	return kategoris, nil
}

func (r *KategoriRepository) Update(id int, kategori *models.Kategori) error {
	if kategori == nil {
		return fmt.Errorf("update kategori: kategori must not be nil")
	}

	result := r.db.Model(&models.Kategori{}).
		Where("id = ?", id).
		Select("Nama").
		Updates(kategori)
	if result.Error != nil {
		return fmt.Errorf("update kategori with ID %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := r.db.Model(&models.Kategori{}).Where("id = ?", id).Count(&count).Error; err != nil {
			return fmt.Errorf("check kategori with ID %d: %w", id, err)
		}
		if count == 0 {
			return fmt.Errorf("update kategori with ID %d: %w", id, gorm.ErrRecordNotFound)
		}
	}
	return nil
}

func (r *KategoriRepository) Delete(id int) error {
	result := r.db.Delete(&models.Kategori{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete kategori with ID %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delete kategori with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
