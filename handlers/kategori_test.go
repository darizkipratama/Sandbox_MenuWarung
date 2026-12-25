package handlers

import (
	"fmt"
	"net/http"
	"testing"

	models "menu_cli/model"
	"menu_cli/service"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type mockKategoriService struct {
	items      []models.Kategori
	lastFilter *service.KategoriFilter
	usedFilter bool
	usedGetAll bool
	err        error
}

func (m *mockKategoriService) Create(kategori *models.Kategori) error {
	if m.err != nil {
		return m.err
	}
	kategori.ID = len(m.items) + 1
	m.items = append(m.items, *kategori)
	return nil
}

func (m *mockKategoriService) GetAll() ([]models.Kategori, error) {
	m.usedGetAll = true
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func (m *mockKategoriService) GetByID(id int) (*models.Kategori, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, item := range m.items {
		if item.ID == id {
			copyItem := item
			return &copyItem, nil
		}
	}
	return nil, fmt.Errorf("kategori %d: %w", id, gorm.ErrRecordNotFound)
}

func (m *mockKategoriService) GetFiltered(filter service.KategoriFilter) ([]models.Kategori, error) {
	m.usedFilter = true
	m.lastFilter = &filter
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func (m *mockKategoriService) Update(id int, kategori *models.Kategori) error {
	if m.err != nil {
		return m.err
	}
	for i := range m.items {
		if m.items[i].ID == id {
			kategori.ID = id
			m.items[i] = *kategori
			return nil
		}
	}
	return fmt.Errorf("kategori %d: %w", id, gorm.ErrRecordNotFound)
}

func (m *mockKategoriService) Delete(id int) error {
	if m.err != nil {
		return m.err
	}
	for i := range m.items {
		if m.items[i].ID == id {
			m.items = append(m.items[:i], m.items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("kategori %d: %w", id, gorm.ErrRecordNotFound)
}

func setupKategoriTestApp(svc KategoriService) *fiber.App {
	app := fiber.New()
	RegisterRoutes(app, NewMenuHandler(&mockMenuService{}), NewKategoriHandler(svc), NewTagMenuHandler(&mockTagMenuService{}))
	return app
}

func TestKategoriEndpoints(t *testing.T) {
	svc := &mockKategoriService{
		items: []models.Kategori{
			{ID: 1, Nama: "Makanan"},
			{ID: 2, Nama: "Minuman"},
		},
	}
	app := setupKategoriTestApp(svc)

	t.Run("POST /api/v1/kategoris", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPost, "/api/v1/kategoris", models.Kategori{Nama: "Snack"})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.Kategori](t, resp)
		if got.ID != 3 || got.Nama != "Snack" {
			t.Fatalf("unexpected kategori: %+v", got)
		}

		badResp := doJSONRequest(t, app, http.MethodPost, "/api/v1/kategoris", models.Kategori{Nama: "   "})
		badResp.Body.Close()
		if badResp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", badResp.StatusCode)
		}
	})

	t.Run("GET /api/v1/kategoris", func(t *testing.T) {
		svc.usedGetAll = false
		svc.usedFilter = false
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/kategoris", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[[]models.Kategori](t, resp)
		if !svc.usedGetAll || len(got) != 3 {
			t.Fatalf("expected GetAll with 3 items, got %d", len(got))
		}

		svc.usedGetAll = false
		svc.usedFilter = false
		filterResp := doJSONRequest(t, app, http.MethodGet, "/api/v1/kategoris?nama=Mak&page=1&page_size=5", nil)
		filterResp.Body.Close()
		if filterResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", filterResp.StatusCode)
		}
		if !svc.usedFilter || svc.lastFilter.Nama != "Mak" || svc.lastFilter.Page != 1 || svc.lastFilter.PageSize != 5 {
			t.Fatalf("unexpected filter call: %+v", svc.lastFilter)
		}
	})

	t.Run("GET /api/v1/kategoris/:id", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/kategoris/1", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.Kategori](t, resp)
		if got.Nama != "Makanan" {
			t.Fatalf("unexpected kategori: %+v", got)
		}

		notFound := doJSONRequest(t, app, http.MethodGet, "/api/v1/kategoris/999", nil)
		notFound.Body.Close()
		if notFound.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", notFound.StatusCode)
		}
	})

	t.Run("PUT /api/v1/kategoris/:id", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPut, "/api/v1/kategoris/1", models.Kategori{Nama: "Hidangan Utama"})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.Kategori](t, resp)
		if got.Nama != "Hidangan Utama" {
			t.Fatalf("unexpected updated kategori: %+v", got)
		}
	})

	t.Run("DELETE /api/v1/kategoris/:id", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodDelete, "/api/v1/kategoris/2", nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
	})
}
