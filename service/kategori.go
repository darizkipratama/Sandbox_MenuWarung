package service

import (
	models "menu_cli/model"
	repositories "menu_cli/repository"
)

type KategoriFilter = repositories.KategoriFilter

// 1 Mendefiniskan Semua Kebutuhan Bisnis (Requirement) dalam bentuk interface
//
//	Kenapa Interface, karena interface harus diimplementasikan
//	Nanti untuk Unit Testing
type KategoriRepository interface {
	// Mendefiniskan Fungsi / Kebutuhan Bisnis Dengan Nama + Parameter Input -> Output
	Create(kategori *models.Kategori) error
	GetAll() ([]models.Kategori, error)
	GetByID(id int) (*models.Kategori, error)
	GetFiltered(filter KategoriFilter) ([]models.Kategori, error)
	Update(id int, kategori *models.Kategori) error
	Delete(id int) error
}

// 2. Menginisialisasi Struct Service property Repository
type KategoriService struct {
	repository KategoriRepository
}

// 3. Fungsi Yang Menerima Input Dari Repository Yang Sudah Memiliki Koneksi Database
func NewKategoriService(repository KategoriRepository) *KategoriService {
	return &KategoriService{repository: repository}
}

// Kumpulan Method Yang Ingin Di Implementasikan
func (s *KategoriService) Create(kategori *models.Kategori) error {
	return s.repository.Create(kategori)
}

func (s *KategoriService) GetAll() ([]models.Kategori, error) {
	return s.repository.GetAll()
}

func (s *KategoriService) GetByID(id int) (*models.Kategori, error) {
	return s.repository.GetByID(id)
}

func (s *KategoriService) GetFiltered(filter KategoriFilter) ([]models.Kategori, error) {
	return s.repository.GetFiltered(filter)
}

func (s *KategoriService) Update(id int, kategori *models.Kategori) error {
	return s.repository.Update(id, kategori)
}

func (s *KategoriService) Delete(id int) error {
	return s.repository.Delete(id)
}
