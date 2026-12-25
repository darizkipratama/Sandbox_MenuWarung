package handlers

import (
	"net/http"
	"strings"

	models "menu_cli/model"
	"menu_cli/service"

	"github.com/gofiber/fiber/v2"
)

type MenuService interface {
	Create(menu *models.MenuWarung) error
	GetAll() ([]models.MenuWarung, error)
	GetByID(id int) (*models.MenuWarung, error)
	GetFiltered(filter service.MenuWarungFilter) ([]models.MenuWarung, error)
	Update(id int, menu *models.MenuWarung) error
	Delete(id int) error
}

type MenuHandler struct {
	menuService MenuService
}

func NewMenuHandler(menuService MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

func (h *MenuHandler) CreateMenu(c *fiber.Ctx) error {
	var payload models.MenuWarung
	if !parseBody(c, &payload) {
		return nil
	}
	if errMsg := validateMenuPayload(&payload); errMsg != "" {
		return badRequest(c, errMsg)
	}
	if err := h.menuService.Create(&payload); err != nil {
		return internalError(c, "failed to create menu", err)
	}
	return c.Status(http.StatusCreated).JSON(payload)
}

func (h *MenuHandler) GetAllMenus(c *fiber.Ctx) error {
	filter, hasFilter, err := parseMenuFilter(c)
	if err != nil {
		return badRequest(c, err.Error())
	}
	if hasFilter {
		menus, err := h.menuService.GetFiltered(filter)
		if err != nil {
			return internalError(c, "failed to filter menus", err)
		}
		return c.JSON(menus)
	}

	menus, err := h.menuService.GetAll()
	if err != nil {
		return internalError(c, "failed to get menus", err)
	}
	return c.JSON(menus)
}

func (h *MenuHandler) GetMenuByID(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "menu")
	if !ok {
		return nil
	}
	menu, err := h.menuService.GetByID(id)
	if err != nil {
		return handleLookupError(c, err, "Menu not found", "failed to get menu")
	}
	return c.JSON(menu)
}

func (h *MenuHandler) UpdateMenu(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "menu")
	if !ok {
		return nil
	}
	var payload models.MenuWarung
	if !parseBody(c, &payload) {
		return nil
	}
	if errMsg := validateMenuPayload(&payload); errMsg != "" {
		return badRequest(c, errMsg)
	}
	if err := h.menuService.Update(id, &payload); err != nil {
		return handleLookupError(c, err, "Menu not found", "failed to update menu")
	}
	payload.ID = id
	return c.JSON(payload)
}

func (h *MenuHandler) DeleteMenu(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "menu")
	if !ok {
		return nil
	}
	if err := h.menuService.Delete(id); err != nil {
		return handleLookupError(c, err, "Menu not found", "failed to delete menu")
	}
	return c.JSON(fiber.Map{"message": "Menu deleted"})
}

func validateMenuPayload(menu *models.MenuWarung) string {
	menu.Nama = strings.TrimSpace(menu.Nama)
	if menu.Nama == "" {
		return "Menu nama is required"
	}
	if menu.Harga < 0 {
		return "Menu harga must not be negative"
	}
	if menu.KategoriID <= 0 {
		return "Menu kategori_id must be greater than 0"
	}
	return ""
}

func parseMenuFilter(c *fiber.Ctx) (service.MenuWarungFilter, bool, error) {
	var filter service.MenuWarungFilter
	hasFilter := false

	if nama := strings.TrimSpace(c.Query("nama")); nama != "" {
		filter.Nama = nama
		hasFilter = true
	}

	ketersediaan, hasKetersediaan, err := parseOptionalBoolQuery(c, "ketersediaan")
	if err != nil {
		return filter, false, err
	}
	if hasKetersediaan {
		filter.Ketersediaan = ketersediaan
		hasFilter = true
	}

	kategoriID, hasKategoriID, err := parseOptionalIntQuery(c, "kategori_id")
	if err != nil {
		return filter, false, err
	}
	if hasKategoriID {
		filter.KategoriID = kategoriID
		hasFilter = true
	}

	minHarga, hasMinHarga, err := parseOptionalFloatQuery(c, "min_harga")
	if err != nil {
		return filter, false, err
	}
	if hasMinHarga {
		filter.MinHarga = minHarga
		hasFilter = true
	}

	maxHarga, hasMaxHarga, err := parseOptionalFloatQuery(c, "max_harga")
	if err != nil {
		return filter, false, err
	}
	if hasMaxHarga {
		filter.MaxHarga = maxHarga
		hasFilter = true
	}

	if filter.MinHarga != nil && filter.MaxHarga != nil && *filter.MinHarga > *filter.MaxHarga {
		return filter, false, fiber.NewError(http.StatusBadRequest, "minimum price must not exceed maximum price")
	}

	page, pageSize, hasPagination, err := parsePaginationQuery(c)
	if err != nil {
		return filter, false, err
	}
	if hasPagination {
		filter.Page = page
		filter.PageSize = pageSize
		hasFilter = true
	}

	return filter, hasFilter, nil
}
