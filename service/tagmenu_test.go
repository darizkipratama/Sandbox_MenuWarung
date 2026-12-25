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

type inMemoryTagMenuRepo struct {
	data   map[int]models.TagMenu
	nextID int
	err    error
}

func newInMemoryTagMenuRepo(seed ...models.TagMenu) *inMemoryTagMenuRepo {
	repo := &inMemoryTagMenuRepo{
		data:   make(map[int]models.TagMenu),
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

func (r *inMemoryTagMenuRepo) Create(tagMenu *models.TagMenu) error {
	if r.err != nil {
		return r.err
	}
	if tagMenu == nil {
		return fmt.Errorf("create tag menu: tag menu must not be nil")
	}
	if tagMenu.ID == 0 {
		tagMenu.ID = r.nextID
	}
	if tagMenu.ID >= r.nextID {
		r.nextID = tagMenu.ID + 1
	}
	r.data[tagMenu.ID] = *tagMenu
	return nil
}

func (r *inMemoryTagMenuRepo) GetAll() ([]models.TagMenu, error) {
	if r.err != nil {
		return nil, r.err
	}
	ids := make([]int, 0, len(r.data))
	for id := range r.data {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	result := make([]models.TagMenu, 0, len(ids))
	for _, id := range ids {
		result = append(result, r.data[id])
	}
	return result, nil
}

func (r *inMemoryTagMenuRepo) GetByID(id int) (*models.TagMenu, error) {
	if r.err != nil {
		return nil, r.err
	}
	item, ok := r.data[id]
	if !ok {
		return nil, fmt.Errorf("get tag menu by ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	copyItem := item
	return &copyItem, nil
}

func (r *inMemoryTagMenuRepo) GetFiltered(filter TagMenuFilter) ([]models.TagMenu, error) {
	if r.err != nil {
		return nil, r.err
	}
	all, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	nama := strings.TrimSpace(filter.Nama)
	filtered := make([]models.TagMenu, 0, len(all))
	for _, item := range all {
		if nama != "" && !containsIgnoreCase(item.Nama, nama) {
			continue
		}
		filtered = append(filtered, item)
	}
	return paginate(filtered, filter.Page, filter.PageSize)
}

func (r *inMemoryTagMenuRepo) Update(id int, tagMenu *models.TagMenu) error {
	if r.err != nil {
		return r.err
	}
	if tagMenu == nil {
		return fmt.Errorf("update tag menu: tag menu must not be nil")
	}
	existing, ok := r.data[id]
	if !ok {
		return fmt.Errorf("update tag menu with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	existing.Nama = tagMenu.Nama
	r.data[id] = existing
	return nil
}

func (r *inMemoryTagMenuRepo) Delete(id int) error {
	if r.err != nil {
		return r.err
	}
	if _, ok := r.data[id]; !ok {
		return fmt.Errorf("delete tag menu with ID %d: %w", id, gorm.ErrRecordNotFound)
	}
	delete(r.data, id)
	return nil
}

func TestTagMenuService_Create(t *testing.T) {
	repo := newInMemoryTagMenuRepo()
	svc := NewTagMenuService(repo)

	input := &models.TagMenu{Nama: "Best Seller"}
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
	if got.Nama != "Best Seller" {
		t.Fatalf("expected Nama %q, got %q", "Best Seller", got.Nama)
	}
}

func TestTagMenuService_GetAll(t *testing.T) {
	repo := newInMemoryTagMenuRepo(
		models.TagMenu{ID: 1, Nama: "Best Seller"},
		models.TagMenu{ID: 2, Nama: "Best Buy"},
	)
	svc := NewTagMenuService(repo)

	got, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetAll() unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d", len(got))
	}
	if got[0].Nama != "Best Seller" || got[1].Nama != "Best Buy" {
		t.Fatalf("unexpected items: %+v", got)
	}
}

func TestTagMenuService_GetByID(t *testing.T) {
	repo := newInMemoryTagMenuRepo(models.TagMenu{ID: 1, Nama: "Best Seller"})
	svc := NewTagMenuService(repo)

	t.Run("found", func(t *testing.T) {
		got, err := svc.GetByID(1)
		if err != nil {
			t.Fatalf("GetByID() unexpected error: %v", err)
		}
		if got.ID != 1 || got.Nama != "Best Seller" {
			t.Fatalf("unexpected tag menu: %+v", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := svc.GetByID(999)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})
}

func TestTagMenuService_GetFiltered(t *testing.T) {
	repo := newInMemoryTagMenuRepo(
		models.TagMenu{ID: 1, Nama: "Best Seller"},
		models.TagMenu{ID: 2, Nama: "Best Buy"},
		models.TagMenu{ID: 3, Nama: "Most Viral"},
	)
	svc := NewTagMenuService(repo)

	t.Run("filter by nama", func(t *testing.T) {
		got, err := svc.GetFiltered(TagMenuFilter{Nama: "Best"})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 items, got %d", len(got))
		}
	})

	t.Run("pagination", func(t *testing.T) {
		got, err := svc.GetFiltered(TagMenuFilter{Page: 2, PageSize: 2})
		if err != nil {
			t.Fatalf("GetFiltered() unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].ID != 3 {
			t.Fatalf("expected [ID=3], got %+v", got)
		}
	})

	t.Run("negative pagination returns error", func(t *testing.T) {
		if _, err := svc.GetFiltered(TagMenuFilter{PageSize: -1}); err == nil {
			t.Fatal("expected error for negative page size, got nil")
		}
	})
}

func TestTagMenuService_Update(t *testing.T) {
	repo := newInMemoryTagMenuRepo(models.TagMenu{ID: 1, Nama: "Best Seller"})
	svc := NewTagMenuService(repo)

	t.Run("success", func(t *testing.T) {
		if err := svc.Update(1, &models.TagMenu{Nama: "Top Pick"}); err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}
		got, err := svc.GetByID(1)
		if err != nil {
			t.Fatalf("GetByID() unexpected error: %v", err)
		}
		if got.Nama != "Top Pick" {
			t.Fatalf("expected updated Nama %q, got %q", "Top Pick", got.Nama)
		}
	})

	t.Run("not found", func(t *testing.T) {
		err := svc.Update(999, &models.TagMenu{Nama: "Lainnya"})
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
		}
	})

	t.Run("nil payload", func(t *testing.T) {
		if err := svc.Update(1, nil); err == nil {
			t.Fatal("expected error for nil tag menu, got nil")
		}
	})
}

func TestTagMenuService_Delete(t *testing.T) {
	repo := newInMemoryTagMenuRepo(models.TagMenu{ID: 1, Nama: "Best Seller"})
	svc := NewTagMenuService(repo)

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

func TestTagMenuService_RepositoryErrorPropagation(t *testing.T) {
	injectedErr := errors.New("database unavailable")
	repo := newInMemoryTagMenuRepo()
	repo.err = injectedErr
	svc := NewTagMenuService(repo)

	if err := svc.Create(&models.TagMenu{Nama: "Test"}); !errors.Is(err, injectedErr) {
		t.Fatalf("Create() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetAll(); !errors.Is(err, injectedErr) {
		t.Fatalf("GetAll() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetByID(1); !errors.Is(err, injectedErr) {
		t.Fatalf("GetByID() expected %v, got %v", injectedErr, err)
	}
	if _, err := svc.GetFiltered(TagMenuFilter{}); !errors.Is(err, injectedErr) {
		t.Fatalf("GetFiltered() expected %v, got %v", injectedErr, err)
	}
	if err := svc.Update(1, &models.TagMenu{Nama: "Test"}); !errors.Is(err, injectedErr) {
		t.Fatalf("Update() expected %v, got %v", injectedErr, err)
	}
	if err := svc.Delete(1); !errors.Is(err, injectedErr) {
		t.Fatalf("Delete() expected %v, got %v", injectedErr, err)
	}
}
