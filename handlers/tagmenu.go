package handlers

import (
	"net/http"
	"strings"

	models "menu_cli/model"
	"menu_cli/service"

	"github.com/gofiber/fiber/v2"
)

type TagMenuService interface {
	Create(tagMenu *models.TagMenu) error
	GetAll() ([]models.TagMenu, error)
	GetByID(id int) (*models.TagMenu, error)
	GetFiltered(filter service.TagMenuFilter) ([]models.TagMenu, error)
	Update(id int, tagMenu *models.TagMenu) error
	Delete(id int) error
}

type TagMenuHandler struct {
	tagMenuService TagMenuService
}

func NewTagMenuHandler(tagMenuService TagMenuService) *TagMenuHandler {
	return &TagMenuHandler{tagMenuService: tagMenuService}
}

func (h *TagMenuHandler) CreateTagMenu(c *fiber.Ctx) error {
	var payload models.TagMenu
	if !parseBody(c, &payload) {
		return nil
	}
	payload.Nama = strings.TrimSpace(payload.Nama)
	if payload.Nama == "" {
		return badRequest(c, "Tag menu nama is required")
	}
	if err := h.tagMenuService.Create(&payload); err != nil {
		return internalError(c, "failed to create tag menu", err)
	}
	return c.Status(http.StatusCreated).JSON(payload)
}

func (h *TagMenuHandler) GetAllTagMenus(c *fiber.Ctx) error {
	filter, hasFilter, err := parseTagMenuFilter(c)
	if err != nil {
		return badRequest(c, err.Error())
	}
	if hasFilter {
		tagMenus, err := h.tagMenuService.GetFiltered(filter)
		if err != nil {
			return internalError(c, "failed to filter tag menus", err)
		}
		return c.JSON(tagMenus)
	}

	tagMenus, err := h.tagMenuService.GetAll()
	if err != nil {
		return internalError(c, "failed to get tag menus", err)
	}
	return c.JSON(tagMenus)
}

func (h *TagMenuHandler) GetTagMenuByID(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "tag menu")
	if !ok {
		return nil
	}
	tagMenu, err := h.tagMenuService.GetByID(id)
	if err != nil {
		return handleLookupError(c, err, "Tag menu not found", "failed to get tag menu")
	}
	return c.JSON(tagMenu)
}

func (h *TagMenuHandler) UpdateTagMenu(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "tag menu")
	if !ok {
		return nil
	}
	var payload models.TagMenu
	if !parseBody(c, &payload) {
		return nil
	}
	payload.Nama = strings.TrimSpace(payload.Nama)
	if payload.Nama == "" {
		return badRequest(c, "Tag menu nama is required")
	}
	if err := h.tagMenuService.Update(id, &payload); err != nil {
		return handleLookupError(c, err, "Tag menu not found", "failed to update tag menu")
	}
	payload.ID = id
	return c.JSON(payload)
}

func (h *TagMenuHandler) DeleteTagMenu(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "tag menu")
	if !ok {
		return nil
	}
	if err := h.tagMenuService.Delete(id); err != nil {
		return handleLookupError(c, err, "Tag menu not found", "failed to delete tag menu")
	}
	return c.JSON(fiber.Map{"message": "Tag menu deleted"})
}

func parseTagMenuFilter(c *fiber.Ctx) (service.TagMenuFilter, bool, error) {
	nama, page, pageSize, hasFilter, err := parseNamaPaginationQuery(c)
	if err != nil {
		return service.TagMenuFilter{}, false, err
	}
	return service.TagMenuFilter{
		Nama:     nama,
		Page:     page,
		PageSize: pageSize,
	}, hasFilter, nil
}
