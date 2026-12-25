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

type mockTagMenuService struct {
	items      []models.TagMenu
	lastFilter *service.TagMenuFilter
	usedFilter bool
	usedGetAll bool
	err        error
}

func (m *mockTagMenuService) Create(tagMenu *models.TagMenu) error {
	if m.err != nil {
		return m.err
	}
	tagMenu.ID = len(m.items) + 1
	m.items = append(m.items, *tagMenu)
	return nil
}

func (m *mockTagMenuService) GetAll() ([]models.TagMenu, error) {
	m.usedGetAll = true
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func (m *mockTagMenuService) GetByID(id int) (*models.TagMenu, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, item := range m.items {
		if item.ID == id {
			copyItem := item
			return &copyItem, nil
		}
	}
	return nil, fmt.Errorf("tag menu %d: %w", id, gorm.ErrRecordNotFound)
}

func (m *mockTagMenuService) GetFiltered(filter service.TagMenuFilter) ([]models.TagMenu, error) {
	m.usedFilter = true
	m.lastFilter = &filter
	if m.err != nil {
		return nil, m.err
	}
	return m.items, nil
}

func (m *mockTagMenuService) Update(id int, tagMenu *models.TagMenu) error {
	if m.err != nil {
		return m.err
	}
	for i := range m.items {
		if m.items[i].ID == id {
			tagMenu.ID = id
			m.items[i] = *tagMenu
			return nil
		}
	}
	return fmt.Errorf("tag menu %d: %w", id, gorm.ErrRecordNotFound)
}

func (m *mockTagMenuService) Delete(id int) error {
	if m.err != nil {
		return m.err
	}
	for i := range m.items {
		if m.items[i].ID == id {
			m.items = append(m.items[:i], m.items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("tag menu %d: %w", id, gorm.ErrRecordNotFound)
}

func setupTagMenuTestApp(svc TagMenuService) *fiber.App {
	app := fiber.New()
	RegisterRoutes(app, NewMenuHandler(&mockMenuService{}), NewKategoriHandler(&mockKategoriService{}), NewTagMenuHandler(svc))
	return app
}

func TestTagMenuEndpoints(t *testing.T) {
	svc := &mockTagMenuService{
		items: []models.TagMenu{
			{ID: 1, Nama: "Best Seller"},
			{ID: 2, Nama: "Most Viral"},
		},
	}
	app := setupTagMenuTestApp(svc)

	t.Run("POST /api/v1/tags", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPost, "/api/v1/tags", models.TagMenu{Nama: "Best Buy"})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.TagMenu](t, resp)
		if got.ID != 3 || got.Nama != "Best Buy" {
			t.Fatalf("unexpected tag menu: %+v", got)
		}

		badResp := doJSONRequest(t, app, http.MethodPost, "/api/v1/tags", models.TagMenu{Nama: ""})
		badResp.Body.Close()
		if badResp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", badResp.StatusCode)
		}
	})

	t.Run("GET /api/v1/tags", func(t *testing.T) {
		svc.usedGetAll = false
		svc.usedFilter = false
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/tags", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[[]models.TagMenu](t, resp)
		if !svc.usedGetAll || len(got) != 3 {
			t.Fatalf("expected GetAll with 3 items, got %d", len(got))
		}

		svc.usedGetAll = false
		svc.usedFilter = false
		filterResp := doJSONRequest(t, app, http.MethodGet, "/api/v1/tags?nama=Best&page=1&page_size=2", nil)
		filterResp.Body.Close()
		if filterResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", filterResp.StatusCode)
		}
		if !svc.usedFilter || svc.lastFilter.Nama != "Best" || svc.lastFilter.Page != 1 || svc.lastFilter.PageSize != 2 {
			t.Fatalf("unexpected filter call: %+v", svc.lastFilter)
		}
	})

	t.Run("GET /api/v1/tags/:id", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodGet, "/api/v1/tags/1", nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.TagMenu](t, resp)
		if got.Nama != "Best Seller" {
			t.Fatalf("unexpected tag menu: %+v", got)
		}

		notFound := doJSONRequest(t, app, http.MethodGet, "/api/v1/tags/999", nil)
		notFound.Body.Close()
		if notFound.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", notFound.StatusCode)
		}
	})

	t.Run("PUT /api/v1/tags/:id", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodPut, "/api/v1/tags/1", models.TagMenu{Nama: "Top Pick"})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		got := decodeJSON[models.TagMenu](t, resp)
		if got.Nama != "Top Pick" {
			t.Fatalf("unexpected updated tag menu: %+v", got)
		}
	})

	t.Run("DELETE /api/v1/tags/:id", func(t *testing.T) {
		resp := doJSONRequest(t, app, http.MethodDelete, "/api/v1/tags/2", nil)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
	})
}
