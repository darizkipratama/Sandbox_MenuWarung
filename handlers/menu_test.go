package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	models "menu_cli/model"
	"menu_cli/service"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type mockMenuService struct {
	items      []models.MenuWarung
	lastFilter *service.MenuWarungFilter
	usedFilter bool
	usedGetAll bool
	err        error
}

func (m *mockMenuService) Create(menu *models.MenuWarung) error {
	if m.err != nil {
		return m.err
	}
	menu.ID = len(m.items) + 1
	m.items = append(m.items, *menu)
	return nil
}

func (m *mockMenuService) GetAll() ([]models.MenuWarung, error) {
	m.usedGetAll = true
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func (m *mockMenuService) GetByID(id int) (*models.MenuWarung, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, item := range m.items {
		if item.ID == id {
			copyItem := item
			return &copyItem, nil
		}
	}
	return nil, fmt.Errorf("menu %d: %w", id, gorm.ErrRecordNotFound)
}

func (m *mockMenuService) GetFiltered(filter service.MenuWarungFilter) ([]models.MenuWarung, error) {
	m.usedFilter = true
	m.lastFilter = &filter
	if m.err != nil {
		return nil, m.err
	}
	var out []models.MenuWarung
	for _, item := range m.items {
		if filter.Nama != "" && !strings.Contains(strings.ToLower(item.Nama), strings.ToLower(filter.Nama)) {
			continue
		}
		if filter.KategoriID != nil && item.KategoriID != *filter.KategoriID {
			continue
		}
		if filter.Ketersediaan != nil && item.Ketersediaan != *filter.Ketersediaan {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

func (m *mockMenuService) Update(id int, menu *models.MenuWarung) error {
	if m.err != nil {
		return m.err
	}
	for i := range m.items {
		if m.items[i].ID == id {
			menu.ID = id
			m.items[i] = *menu
			return nil
		}
	}
	return fmt.Errorf("menu %d: %w", id, gorm.ErrRecordNotFound)
}

func (m *mockMenuService) Delete(id int) error {
	if m.err != nil {
		return m.err
	}
	for i := range m.items {
		if m.items[i].ID == id {
			m.items = append(m.items[:i], m.items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("menu %d: %w", id, gorm.ErrRecordNotFound)
}

func setupMenuTestApp(svc MenuService) *fiber.App {
	app := fiber.New()
	RegisterRoutes(app, NewMenuHandler(svc), NewKategoriHandler(&mockKategoriService{}), NewTagMenuHandler(&mockTagMenuService{}))
	return app
}

func TestMenuEndpoints(t *testing.T) {
	svc := &mockMenuService{
		items: []models.MenuWarung{
			{ID: 1, Nama: "Nasi Goreng", Harga: 20000, Ketersediaan: true, KategoriID: 1},
			{ID: 2, Nama: "Es Teh", Harga: 5000, Ketersediaan: false, KategoriID: 2},
		},
	}
	app := setupMenuTestApp(svc)

	t.Run("POST /api/v1/menus creates menu", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPost, "/api/v1/menus", models.MenuWarung{
			Nama:         "Mie Ayam",
			Harga:        15000,
			Ketersediaan: true,
			KategoriID:   1,
		})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.MenuWarung](t, resp)
		if got.ID != 3 || got.Nama != "Mie Ayam" {
			t.Fatalf("unexpected created menu: %+v", got)
		}
	})

	t.Run("POST /api/v1/menus rejects invalid payload", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPost, "/api/v1/menus", models.MenuWarung{
			Nama:       " ",
			Harga:      -100,
			KategoriID: 0,
		})
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("GET /api/v1/menus calls GetAll without query params", func(t *testing.T) {
		svc.usedGetAll = false
		svc.usedFilter = false
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/menus", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[[]models.MenuWarung](t, resp)
		if !svc.usedGetAll || svc.usedFilter {
			t.Fatalf("expected GetAll to be called without GetFiltered")
		}
		if len(got) != 3 {
			t.Fatalf("expected 3 menus, got %d", len(got))
		}
	})

	t.Run("GET /api/v1/menus with query params calls GetFiltered", func(t *testing.T) {
		svc.usedGetAll = false
		svc.usedFilter = false
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/menus?nama=Nasi&ketersediaan=true&kategori_id=1&min_harga=1000&max_harga=30000&page=1&page_size=10", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[[]models.MenuWarung](t, resp)
		if !svc.usedFilter || svc.usedGetAll || svc.lastFilter == nil {
			t.Fatalf("expected GetFiltered to be called")
		}
		if svc.lastFilter.Nama != "Nasi" || *svc.lastFilter.KategoriID != 1 || !*svc.lastFilter.Ketersediaan {
			t.Fatalf("unexpected filter: %+v", svc.lastFilter)
		}
		if len(got) != 1 || got[0].ID != 1 {
			t.Fatalf("unexpected filtered menus: %+v", got)
		}
	})

	t.Run("GET /api/v1/menus rejects invalid query params", func(t *testing.T) {
		for _, target := range []string{
			"/api/v1/menus?ketersediaan=notabool",
			"/api/v1/menus?min_harga=50000&max_harga=10000",
			"/api/v1/menus?page=-1",
		} {
			resp := doJSONRequest(t, app, http.MethodGet, target, nil)
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("%s: expected 400, got %d", target, resp.StatusCode)
			}
		}
	})

	t.Run("GET /api/v1/menus/:id returns menu and handles errors", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/menus/1", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.MenuWarung](t, resp)
		if got.ID != 1 {
			t.Fatalf("expected ID 1, got %d", got.ID)
		}

		badResp := doJSONRequest(t, app, http.MethodGet, "/api/v1/menus/abc", nil)
		badResp.Body.Close()
		if badResp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", badResp.StatusCode)
		}

		notFoundResp := doJSONRequest(t, app, http.MethodGet, "/api/v1/menus/999", nil)
		notFoundResp.Body.Close()
		if notFoundResp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", notFoundResp.StatusCode)
		}
	})

	t.Run("PUT /api/v1/menus/:id updates menu", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPut, "/api/v1/menus/1", models.MenuWarung{
			Nama:         "Nasi Goreng Spesial",
			Harga:        25000,
			Ketersediaan: true,
			KategoriID:   1,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.MenuWarung](t, resp)
		if got.Nama != "Nasi Goreng Spesial" || got.Harga != 25000 {
			t.Fatalf("unexpected updated menu: %+v", got)
		}
	})

	t.Run("DELETE /api/v1/menus/:id deletes menu", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodDelete, "/api/v1/menus/2", nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}

		notFoundResp := doJSONRequest(t, app, http.MethodDelete, "/api/v1/menus/2", nil)
		notFoundResp.Body.Close()
		if notFoundResp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404 after delete, got %d", notFoundResp.StatusCode)
		}
	})

	t.Run("internal errors map to 500", func(t *testing.T) {
		errSvc := &mockMenuService{err: errors.New("db down")}
		errApp := setupMenuTestApp(errSvc)
		resp := doJSONRequest(t, errApp, http.MethodGet, "/api/v1/menus/1", nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", resp.StatusCode)
		}
	})
}
