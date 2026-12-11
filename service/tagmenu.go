package service

import (
	models "menu_cli/model"
	repositories "menu_cli/repository"
)

type TagMenuFilter = repositories.TagMenuFilter

type TagMenuRepository interface {
	Create(tagMenu *models.TagMenu) error
	GetAll() ([]models.TagMenu, error)
	GetByID(id int) (*models.TagMenu, error)
	GetFiltered(filter TagMenuFilter) ([]models.TagMenu, error)
	Update(id int, tagMenu *models.TagMenu) error
	Delete(id int) error
}

type TagMenuService struct {
	repository TagMenuRepository
}

func NewTagMenuService(repository TagMenuRepository) *TagMenuService {
	return &TagMenuService{repository: repository}
}

func (s *TagMenuService) Create(tagMenu *models.TagMenu) error {
	return s.repository.Create(tagMenu)
}

func (s *TagMenuService) GetAll() ([]models.TagMenu, error) {
	return s.repository.GetAll()
}

func (s *TagMenuService) GetByID(id int) (*models.TagMenu, error) {
	return s.repository.GetByID(id)
}

func (s *TagMenuService) GetFiltered(filter TagMenuFilter) ([]models.TagMenu, error) {
	return s.repository.GetFiltered(filter)
}

func (s *TagMenuService) Update(id int, tagMenu *models.TagMenu) error {
	return s.repository.Update(id, tagMenu)
}

func (s *TagMenuService) Delete(id int) error {
	return s.repository.Delete(id)
}
