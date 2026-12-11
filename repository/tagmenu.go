package repository

import (
	"fmt"
	"strings"

	models "menu_cli/model"

	"gorm.io/gorm"
)

type TagMenuRepository struct {
	db *gorm.DB
}

type TagMenuFilter struct {
	Nama     string
	Page     int
	PageSize int
}

func NewTagMenuRepository(db *gorm.DB) *TagMenuRepository {
	return &TagMenuRepository{db: db}
}

func (r *TagMenuRepository) Create(tagMenu *models.TagMenu) error {
	if err := r.db.Create(tagMenu).Error; err != nil {
		return fmt.Errorf("create tag menu: %w", err)
	}
	return nil
}

func (r *TagMenuRepository) GetAll() ([]models.TagMenu, error) {
	var tagMenus []models.TagMenu
	if err := r.db.Find(&tagMenus).Error; err != nil {
		return nil, fmt.Errorf("get all tag menu: %w", err)
	}
	return tagMenus, nil
}

func (r *TagMenuRepository) GetByID(id int) (*models.TagMenu, error) {
	var tagMenu models.TagMenu
	if err := r.db.First(&tagMenu, id).Error; err != nil {
		return nil, fmt.Errorf("get tag menu by ID %d: %w", id, err)
	}
	return &tagMenu, nil
}

func (r *TagMenuRepository) GetFiltered(filter TagMenuFilter) ([]models.TagMenu, error) {
	if filter.Page < 0 || filter.PageSize < 0 {
		return nil, fmt.Errorf("page and page size must not be negative")
	}

	query := r.db.Model(&models.TagMenu{})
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

	var tagMenus []models.TagMenu
	if err := query.Find(&tagMenus).Error; err != nil {
		return nil, fmt.Errorf("get filtered tag menu: %w", err)
	}
	return tagMenus, nil
}

func (r *TagMenuRepository) Update(id int, tagMenu *models.TagMenu) error {
	if tagMenu == nil {
		return fmt.Errorf("update tag menu: tag menu must not be nil")
	}

	result := r.db.Model(&models.TagMenu{}).
		Where("id = ?", id).
		Select("Nama").
		Updates(tagMenu)
	if result.Error != nil {
		return fmt.Errorf("update tag menu with ID %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := r.db.Model(&models.TagMenu{}).Where("id = ?", id).Count(&count).Error; err != nil {
			return fmt.Errorf("check tag menu with ID %d: %w", id, err)
		}
		if count == 0 {
			return fmt.Errorf("update tag menu with ID %d: %w", id, gorm.ErrRecordNotFound)
		}
	}
	return nil
}

func (r *TagMenuRepository) Delete(id int) error {
	result := r.db.Delete(&models.TagMenu{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete tag menu with ID %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delete tag menu with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
