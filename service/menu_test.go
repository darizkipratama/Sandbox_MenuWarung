package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"

	models "menu_cli/model"

	"gorm.io/gorm"
)

type inMemoryMenuWarungRepo struct {
	data   map[int]models.MenuWarung
	nextID int
	err    error
}

func newInMemoryMenuWarungRepo(seed ...models.MenuWarung) *inMemoryMenuWarungRepo {
	repo := &inMemoryMenuWarungRepo{
		data:   make(map[int]models.MenuWarung),
		nextID: 1,
	}
	for _, item := range seed {
		if item.ID == 0 {
			item.ID = repo.nextID
		}
		if item.ID >= repo.nextID {
			repo.nextID = item.ID + 1
		}
		repo.data[item.ID] = item
	}
	return repo
}

func (r *inMemoryMenuWarungRepo) Create(menu *models.MenuWarung) error {
	if r.err != nil {
		return r.err
	}
	if menu == nil {
		return fmt.Errorf("create menu warung: menu must not be nil")
	}
	if menu.ID == 0 {
		menu.ID = r.nextID
	}
	if menu.ID >= r.nextID {
		r.nextID = menu.ID + 1
	}
	r.data[menu.ID] = *menu
	return nil
}

func (r *inMemoryMenuWarungRepo) GetAll() ([]models.MenuWarung, error) {
	if r.err != nil {
		return nil, r.err
	}
	ids := make([]int, 0, len(r.data))
	for id := range r.data {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	result := make([]models.MenuWarung, 0, len(ids))
	for _, id := range ids {
		result = append(result, r.data[id])
	}
	return result, nil
}

func (r *inMemoryMenuWarungRepo) GetByID(id int) (*models.MenuWarung, error) {
	if r.err != nil {
		return nil, r.err
	}
	item, ok := r.data[id]
	if !ok {
		return nil, fmt.Errorf("get menu warung by ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	copyItem := item
	return &copyItem, nil
}

func (r *inMemoryMenuWarungRepo) GetFiltered(filter MenuWarungFilter) ([]models.MenuWarung, error) {
	if r.err != nil {
		return nil, r.err
	}
	if filter.MinHarga != nil && filter.MaxHarga != nil && *filter.MinHarga > *filter.MaxHarga {
		return nil, fmt.Errorf("minimum price must not exceed maximum price")
	}

	all, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	nama := strings.TrimSpace(filter.Nama)
	filtered := make([]models.MenuWarung, 0, len(all))
	for _, item := range all {
		if nama != "" && !containsIgnoreCase(item.Nama, nama) {
			continue
		}
		if filter.Ketersediaan != nil && item.Ketersediaan != *filter.Ketersediaan {
			continue
		}
		if filter.KategoriID != nil && item.KategoriID != *filter.KategoriID {
			continue
		}
		if filter.MinHarga != nil && item.Harga < *filter.MinHarga {
			continue
		}
		if filter.MaxHarga != nil && item.Harga > *filter.MaxHarga {
			continue
		}
		filtered = append(filtered, item)
	}
	return paginate(filtered, filter.Page, filter.PageSize)
}

func (r *inMemoryMenuWarungRepo) Update(id int, menu *models.MenuWarung) error {
	if r.err != nil {
		return r.err
	}
	if menu == nil {
		return fmt.Errorf("update menu warung: menu must not be nil")
	}
	existing, ok := r.data[id]
	if !ok {
		return fmt.Errorf("update menu warung with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	existing.Nama = menu.Nama
	existing.Harga = menu.Harga
	existing.Ketersediaan = menu.Ketersediaan
	existing.KategoriID = menu.KategoriID
	r.data[id] = existing
	return nil
}

func (r *inMemoryMenuWarungRepo) Delete(id int) error {
	if r.err != nil {
		return r.err
	}
	if _, ok := r.data[id]; !ok {
		return fmt.Errorf("delete menu warung with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	delete(r.data, id)
	return nil
}

func TestMenuWarungService_Create(t *testing.T) {
	repo := newInMemoryMenuWarungRepo()
	svc := NewMenuWarungService(repo)

	input := &models.MenuWarung{
		Nama:         "Nasi Goreng",
		Harga:        20000,
		Ketersediaan: true,
		KategoriID:   1,
	}
	if err := svc.Create(input); err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if input.ID != 1 {
		t.Fatalf("expected assigned ID 1, got %d", input.ID)
	}

	got, err := svc.GetByID(1)
	if err != nil {
		t.Fatalf("GetByID() unexpected error: %v", err)
	}
	if got.Nama != "Nasi Goreng" || got.Harga != 20000 || !got.Ketersediaan || got.KategoriID != 1 {
		t.Fatalf("unexpected menu: %+v", got)
	}
}

func TestMenuWarungService_GetAll_ZeroesIDs(t *testing.T) {
	repo := newInMemoryMenuWarungRepo(
		models.MenuWarung{ID: 10, Nama: "Nasi Goreng", Harga: 20000, Ketersediaan: true, KategoriID: 1},
		models.MenuWarung{ID: 20, Nama: "Es Teh", Harga: 5000, Ketersediaan: true, KategoriID: 2},
	)
	svc := NewMenuWarungService(repo)

	got, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetAll() unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d", len(got))
	}
	for i, item := range got {
		if item.ID != 0 {
			t.Fatalf("expected item[%d].ID to be zeroed by service, got %d", i, item.ID)
		}
	}
	if got[0].Nama != "Nasi Goreng" || got[1].Nama != "Es Teh" {
		t.Fatalf("unexpected items: %+v", got)
	}
}

func TestMenuWarungService_GetByID(t *testing.T) {
	repo := newInMemoryMenuWarungRepo(
		models.MenuWarung{ID: 1, Nama: "Mie Ayam", Harga: 15000, Ketersediaan: true, KategoriID: 1},
	)
	svc := NewMenuWarungService(repo)

	t.Run("found", func(t *testing.T) {
		got, err := svc.GetByID(1)
		if err != nil {
			t.Fatalf("GetByID() unexpected error: %v", err)
		}
		if got.ID != 1 || got.Nama != "Mie Ayam" {
			t.Fatalf("unexpected menu: %+v", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := svc.GetByID(999)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})
}

func TestMenuWarungService_GetFiltered(t *testing.T) {
	repo := newInMemoryMenuWarungRepo(
		models.MenuWarung{ID: 1, Nama: "Nasi Goreng", Harga: 20000, Ketersediaan: true, KategoriID: 1},
		models.MenuWarung{ID: 2, Nama: "Nasi Uduk", Harga: 15000, Ketersediaan: false, KategoriID: 1},
		models.MenuWarung{ID: 3, Nama: "Es Teh Manis", Harga: 5000, Ketersediaan: true, KategoriID: 2},
		models.MenuWarung{ID: 4, Nama: "Ayam Bakar", Harga: 30000, Ketersediaan: true, KategoriID: 1},
	)
	svc := NewMenuWarungService(repo)

	t.Run("filter by nama and availability", func(t *testing.T) {
		got, err := svc.GetFiltered(MenuWarungFilter{
			Nama:         "Nasi",
			Ketersediaan: ptr(true),
		})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].ID != 1 {
			t.Fatalf("expected [ID=1], got %+v", got)
		}
	})

	t.Run("filter by kategori and price range", func(t *testing.T) {
		got, err := svc.GetFiltered(MenuWarungFilter{
			KategoriID: ptr(1),
			MinHarga:   ptr(15000.0),
			MaxHarga:   ptr(25000.0),
		})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 items, got %d", len(got))
		}
	})

	t.Run("pagination", func(t *testing.T) {
		got, err := svc.GetFiltered(MenuWarungFilter{Page: 2, PageSize: 2})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 2 || got[0].ID != 3 || got[1].ID != 4 {
			t.Fatalf("expected [ID=3, ID=4], got %+v", got)
		}
	})

	t.Run("invalid price range", func(t *testing.T) {
		_, err := svc.GetFiltered(MenuWarungFilter{
			MinHarga: ptr(30000.0),
			MaxHarga: ptr(10000.0),
		})
		if err == nil {
			t.Fatal("expected error when min price exceeds max price, got nil")
		}
	})
}

func TestMenuWarungService_Update(t *testing.T) {
	repo := newInMemoryMenuWarungRepo(
		models.MenuWarung{ID: 1, Nama: "Nasi Goreng", Harga: 20000, Ketersediaan: true, KategoriID: 1},
	)
	svc := NewMenuWarungService(repo)

	t.Run("success", func(t *testing.T) {
		err := svc.Update(1, &models.MenuWarung{
			Nama:         "Nasi Goreng Spesial",
			Harga:        25000,
			Ketersediaan: false,
			KategoriID:   2,
		})
		if err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}
		got, err := svc.GetByID(1)
		if err != nil {
			t.Fatalf("GetByID() unexpected error: %v", err)
		}
		if got.Nama != "Nasi Goreng Spesial" || got.Harga != 25000 || got.Ketersediaan || got.KategoriID != 2 {
			t.Fatalf("unexpected updated menu: %+v", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		err := svc.Update(999, &models.MenuWarung{Nama: "Unknown"})
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})

	t.Run("nil payload", func(t *testing.T) {
		if err := svc.Update(1, nil); err == nil {
			t.Fatal("expected error for nil menu, got nil")
		}
	})
}

func TestMenuWarungService_Delete(t *testing.T) {
	repo := newInMemoryMenuWarungRepo(
		models.MenuWarung{ID: 1, Nama: "Nasi Goreng", Harga: 20000, Ketersediaan: true, KategoriID: 1},
	)
	svc := NewMenuWarungService(repo)

	t.Run("success", func(t *testing.T) {
		if err := svc.Delete(1); err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}
		_, err := svc.GetByID(1)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound after delete, got %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		err := svc.Delete(999)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})
}

func TestMenuWarungService_RepositoryErrorPropagation(t *testing.T) {
	injectedErr := errors.New("database unavailable")
	repo := newInMemoryMenuWarungRepo()
	repo.err = injectedErr
	svc := NewMenuWarungService(repo)

	if err := svc.Create(&models.MenuWarung{Nama: "Test"}); !errors.Is(err, injectedErr) {
		t.Fatalf("Create() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetAll(); !errors.Is(err, injectedErr) {
		t.Fatalf("GetAll() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetByID(1); !errors.Is(err, injectedErr) {
		t.Fatalf("GetByID() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetFiltered(MenuWarungFilter{}); !errors.Is(err, injectedErr) {
		t.Fatalf("GetFiltered() expected %v, got %v", injectedErr, err)
	}
	if err := svc.Update(1, &models.MenuWarung{Nama: "Test"}); !errors.Is(err, injectedErr) {
		t.Fatalf("Update() expected %v, got %v", injectedErr, err)
	}
	if err := svc.Delete(1); !errors.Is(err, injectedErr) {
		t.Fatalf("Delete() expected %v, got %v", injectedErr, err)
	}
}
