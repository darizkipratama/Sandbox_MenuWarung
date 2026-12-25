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

type inMemoryKategoriRepo struct {
	data   map[int]models.Kategori
	nextID int
	err    error
}

func newInMemoryKategoriRepo(seed ...models.Kategori) *inMemoryKategoriRepo {
	repo := &inMemoryKategoriRepo{
		data:   make(map[int]models.Kategori),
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

func (r *inMemoryKategoriRepo) Create(kategori *models.Kategori) error {
	if r.err != nil {
		return r.err
	}
	if kategori == nil {
		return fmt.Errorf("create kategori: kategori must not be nil")
	}
	if kategori.ID == 0 {
		kategori.ID = r.nextID
	}
	if kategori.ID >= r.nextID {
		r.nextID = kategori.ID + 1
	}
	r.data[kategori.ID] = *kategori
	return nil
}

func (r *inMemoryKategoriRepo) GetAll() ([]models.Kategori, error) {
	if r.err != nil {
		return nil, r.err
	}
	ids := make([]int, 0, len(r.data))
	for id := range r.data {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	result := make([]models.Kategori, 0, len(ids))
	for _, id := range ids {
		result = append(result, r.data[id])
	}
	return result, nil
}

func (r *inMemoryKategoriRepo) GetByID(id int) (*models.Kategori, error) {
	if r.err != nil {
		return nil, r.err
	}
	item, ok := r.data[id]
	if !ok {
		return nil, fmt.Errorf("get kategori by ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	copyItem := item
	return &copyItem, nil
}

func (r *inMemoryKategoriRepo) GetFiltered(filter KategoriFilter) ([]models.Kategori, error) {
	if r.err != nil {
		return nil, r.err
	}
	all, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	nama := strings.TrimSpace(filter.Nama)
	filtered := make([]models.Kategori, 0, len(all))
	for _, item := range all {
		if nama != "" && !containsIgnoreCase(item.Nama, nama) {
			continue
		}
		filtered = append(filtered, item)
	}
	return paginate(filtered, filter.Page, filter.PageSize)
}

func (r *inMemoryKategoriRepo) Update(id int, kategori *models.Kategori) error {
	if r.err != nil {
		return r.err
	}
	if kategori == nil {
		return fmt.Errorf("update kategori: kategori must not be nil")
	}
	existing, ok := r.data[id]
	if !ok {
		return fmt.Errorf("update kategori with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	existing.Nama = kategori.Nama
	r.data[id] = existing
	return nil
}

func (r *inMemoryKategoriRepo) Delete(id int) error {
	if r.err != nil {
		return r.err
	}
	if _, ok := r.data[id]; !ok {
		return fmt.Errorf("delete kategori with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	delete(r.data, id)
	return nil
}

func TestKategoriService_Create(t *testing.T) {
	repo := newInMemoryKategoriRepo()
	svc := NewKategoriService(repo)

	input := &models.Kategori{Nama: "Makanan"}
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
	if got.Nama != "Makanan" {
		t.Fatalf("expected Nama %q, got %q", "Makanan", got.Nama)
	}
}

func TestKategoriService_GetAll(t *testing.T) {
	repo := newInMemoryKategoriRepo(
		models.Kategori{ID: 1, Nama: "Makanan"},
		models.Kategori{ID: 2, Nama: "Minuman"},
	)
	svc := NewKategoriService(repo)

	got, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetAll() unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d", len(got))
	}
	if got[0].Nama != "Makanan" || got[1].Nama != "Minuman" {
		t.Fatalf("unexpected items: %+v", got)
	}
}

func TestKategoriService_GetByID(t *testing.T) {
	repo := newInMemoryKategoriRepo(models.Kategori{ID: 1, Nama: "Makanan"})
	svc := NewKategoriService(repo)

	t.Run("found", func(t *testing.T) {
		got, err := svc.GetByID(1)
		if err != nil {
			t.Fatalf("GetByID() unexpected error: %v", err)
		}
		if got.ID != 1 || got.Nama != "Makanan" {
			t.Fatalf("unexpected kategori: %+v", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := svc.GetByID(999)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})
}

func TestKategoriService_GetFiltered(t *testing.T) {
	repo := newInMemoryKategoriRepo(
		models.Kategori{ID: 1, Nama: "Makanan Berat"},
		models.Kategori{ID: 2, Nama: "Makanan Ringan"},
		models.Kategori{ID: 3, Nama: "Minuman Dingin"},
	)
	svc := NewKategoriService(repo)

	t.Run("filter by nama", func(t *testing.T) {
		got, err := svc.GetFiltered(KategoriFilter{Nama: "Makanan"})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 items, got %d", len(got))
		}
	})

	t.Run("pagination", func(t *testing.T) {
		got, err := svc.GetFiltered(KategoriFilter{Page: 2, PageSize: 2})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].ID != 3 {
			t.Fatalf("expected [ID=3], got %+v", got)
		}
	})

	t.Run("negative pagination returns error", func(t *testing.T) {
		if _, err := svc.GetFiltered(KategoriFilter{Page: -1}); err == nil {
			t.Fatal("expected error for negative page, got nil")
		}
	})
}

func TestKategoriService_Update(t *testing.T) {
	repo := newInMemoryKategoriRepo(models.Kategori{ID: 1, Nama: "Makanan"})
	svc := NewKategoriService(repo)

	t.Run("success", func(t *testing.T) {
		if err := svc.Update(1, &models.Kategori{Nama: "Hidangan Utama"}); err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}
		got, err := svc.GetByID(1)
		if err != nil {
			t.Fatalf("GetByID() unexpected error: %v", err)
		}
		if got.Nama != "Hidangan Utama" {
			t.Fatalf("expected updated Nama %q, got %q", "Hidangan Utama", got.Nama)
		}
	})

	t.Run("not found", func(t *testing.T) {
		err := svc.Update(999, &models.Kategori{Nama: "Lainnya"})
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})

	t.Run("nil payload", func(t *testing.T) {
		if err := svc.Update(1, nil); err == nil {
			t.Fatal("expected error for nil kategori, got nil")
		}
	})
}

func TestKategoriService_Delete(t *testing.T) {
	repo := newInMemoryKategoriRepo(models.Kategori{ID: 1, Nama: "Makanan"})
	svc := NewKategoriService(repo)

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

func TestKategoriService_RepositoryErrorPropagation(t *testing.T) {
	injectedErr := errors.New("database unavailable")
	repo := newInMemoryKategoriRepo()
	repo.err = injectedErr
	svc := NewKategoriService(repo)

	if err := svc.Create(&models.Kategori{Nama: "Test"}); !errors.Is(err, injectedErr) {
		t.Fatalf("Create() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetAll(); !errors.Is(err, injectedErr) {
		t.Fatalf("GetAll() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetByID(1); !errors.Is(err, injectedErr) {
		t.Fatalf("GetByID() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetFiltered(KategoriFilter{}); !errors.Is(err, injectedErr) {
		t.Fatalf("GetFiltered() expected %v, got %v", injectedErr, err)
	}
	if err := svc.Update(1, &models.Kategori{Nama: "Test"}); !errors.Is(err, injectedErr) {
		t.Fatalf("Update() expected %v, got %v", injectedErr, err)
	}
	if err := svc.Delete(1); !errors.Is(err, injectedErr) {
		t.Fatalf("Delete() expected %v, got %v", injectedErr, err)
	}
}
