package service

import (
	models "menu_cli/model"
	repositories "menu_cli/repository"
)

type MenuWarungFilter = repositories.MenuWarungFilter

type MenuWarungRepository interface {
	Create(menu *models.MenuWarung) error
	GetAll() ([]models.MenuWarung, error)
	GetByID(id int) (*models.MenuWarung, error)
	GetFiltered(filter MenuWarungFilter) ([]models.MenuWarung, error)
	Update(id int, menu *models.MenuWarung) error
	Delete(id int) error
}

type MenuWarungService struct {
	repository MenuWarungRepository
}

func NewMenuWarungService(repository MenuWarungRepository) *MenuWarungService {
	return &MenuWarungService{repository: repository}
}

func (s *MenuWarungService) Create(menu *models.MenuWarung) error {
	return s.repository.Create(menu)
}

func (s *MenuWarungService) GetAll() ([]models.MenuWarung, error) {
	var data, err = s.repository.GetAll()
	if err != nil {
		return nil, err
	}
	for i := range data {
		data[i].ID = 0
	}
	return data, nil
	// return s.repository.GetAll()
}

func (s *MenuWarungService) GetByID(id int) (*models.MenuWarung, error) {
	return s.repository.GetByID(id)
}

func (s *MenuWarungService) GetFiltered(filter MenuWarungFilter) ([]models.MenuWarung, error) {
	return s.repository.GetFiltered(filter)
}

func (s *MenuWarungService) Update(id int, menu *models.MenuWarung) error {
	return s.repository.Update(id, menu)
}

func (s *MenuWarungService) Delete(id int) error {
	return s.repository.Delete(id)
}
