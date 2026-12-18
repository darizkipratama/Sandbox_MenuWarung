package repository

import (
	"fmt"
	"strings"

	models "menu_cli/model"

	"gorm.io/gorm"
)

type MenuWarungRepository struct {
	db *gorm.DB
}

type MenuWarungFilter struct {
	Nama         string
	Ketersediaan *bool
	KategoriID   *int
	MinHarga     *float64
	MaxHarga     *float64
	Page         int
	PageSize     int
}

func NewMenuWarungRepository(db *gorm.DB) *MenuWarungRepository {
	return &MenuWarungRepository{db: db}
}

func (r *MenuWarungRepository) Create(menu *models.MenuWarung) error {
	if err := r.db.Create(menu).Error; err != nil {
		return fmt.Errorf("create menu warung: %w", err)
	}
	return nil
}

func (r *MenuWarungRepository) GetAll() ([]models.MenuWarung, error) {
	var menus []models.MenuWarung
	if err := r.db.Preload("KategoriForeignKey").Find(&menus).Error; err != nil { // SELECT * FROM menus
		return nil, fmt.Errorf("get all menu warung: %w", err)
	}
	return menus, nil
}

func (r *MenuWarungRepository) GetByID(id int) (*models.MenuWarung, error) {
	var menu models.MenuWarung
	if err := r.db.First(&menu, id).Error; err != nil {
		return nil, fmt.Errorf("get menu warung by ID %d: %w", id, err)
	}
	return &menu, nil
}

func (r *MenuWarungRepository) GetFiltered(filter MenuWarungFilter) ([]models.MenuWarung, error) {
	if filter.Page < 0 || filter.PageSize < 0 {
		return nil, fmt.Errorf("page and page size must not be negative")
	}
	if filter.MinHarga != nil && filter.MaxHarga != nil && *filter.MinHarga > *filter.MaxHarga {
		return nil, fmt.Errorf("minimum price must not exceed maximum price")
	}

	query := r.db.Model(&models.MenuWarung{})
	if nama := strings.TrimSpace(filter.Nama); nama != "" {
		query = query.Where("nama LIKE ?", "%"+nama+"%")
	}
	if filter.Ketersediaan != nil {
		query = query.Where("ketersediaan = ?", *filter.Ketersediaan)
	}
	if filter.KategoriID != nil {
		query = query.Where("kategori_id = ?", *filter.KategoriID)
	}
	if filter.MinHarga != nil {
		query = query.Where("harga >= ?", *filter.MinHarga)
	}
	if filter.MaxHarga != nil {
		query = query.Where("harga <= ?", *filter.MaxHarga)
	}
	if filter.PageSize > 0 {
		page := filter.Page
		if page == 0 {
			page = 1
		}
		query = query.Offset((page - 1) * filter.PageSize).Limit(filter.PageSize)
	}

	var menus []models.MenuWarung
	if err := query.Find(&menus).Error; err != nil {
		return nil, fmt.Errorf("get filtered menu warung: %w", err)
	}
	return menus, nil
}

func (r *MenuWarungRepository) Update(id int, menu *models.MenuWarung) error {
	if menu == nil {
		return fmt.Errorf("update menu warung: menu must not be nil")
	}

	result := r.db.Model(&models.MenuWarung{}).
		Where("id = ?", id).
		Select("Nama", "Harga", "Ketersediaan", "KategoriID").
		Updates(menu)
	if result.Error != nil {
		return fmt.Errorf("update menu warung with ID %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := r.db.Model(&models.MenuWarung{}).Where("id = ?", id).Count(&count).Error; err != nil {
			return fmt.Errorf("check menu warung with ID %d: %w", id, err)
		}
		if count == 0 {
			return fmt.Errorf("update menu warung with ID %d: %w", id, gorm.ErrRecordNotFound)
		}
	}
	return nil
}

func (r *MenuWarungRepository) Delete(id int) error {
	result := r.db.Delete(&models.MenuWarung{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete menu warung with ID %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delete menu warung with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
