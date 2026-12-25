package handlers

import (
	"net/http"
	"strings"

	models "menu_cli/model"
	"menu_cli/service"

	"github.com/gofiber/fiber/v2"
)

type KategoriService interface {
	Create(kategori *models.Kategori) error
	GetAll() ([]models.Kategori, error)
	GetByID(id int) (*models.Kategori, error)
	GetFiltered(filter service.KategoriFilter) ([]models.Kategori, error)
	Update(id int, kategori *models.Kategori) error
	Delete(id int) error
}

type KategoriHandler struct {
	kategoriService KategoriService
}

func NewKategoriHandler(kategoriService KategoriService) *KategoriHandler {
	return &KategoriHandler{kategoriService: kategoriService}
}

func (h *KategoriHandler) CreateKategori(c *fiber.Ctx) error {
	var payload models.Kategori
	if !parseBody(c, &payload) {
		return nil
	}
	payload.Nama = strings.TrimSpace(payload.Nama)
	if payload.Nama == "" {
		return badRequest(c, "Kategori nama is required")
	}
	if err := h.kategoriService.Create(&payload); err != nil {
		return internalError(c, "failed to create kategori", err)
	}
	return c.Status(http.StatusCreated).JSON(payload)
}

func (h *KategoriHandler) GetAllKategoris(c *fiber.Ctx) error {
	filter, hasFilter, err := parseKategoriFilter(c)
	if err != nil {
		return badRequest(c, err.Error())
	}
	if hasFilter {
		kategoris, err := h.kategoriService.GetFiltered(filter)
		if err != nil {
			return internalError(c, "failed to filter kategoris", err)
		}
		return c.JSON(kategoris)
	}

	kategoris, err := h.kategoriService.GetAll()
	if err != nil {
		return internalError(c, "failed to get kategoris", err)
	}
	return c.JSON(kategoris)
}

func (h *KategoriHandler) GetKategoriByID(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "kategori")
	if !ok {
		return nil
	}
	kategori, err := h.kategoriService.GetByID(id)
	if err != nil {
		return handleLookupError(c, err, "Kategori not found", "failed to get kategori")
	}
	return c.JSON(kategori)
}

func (h *KategoriHandler) UpdateKategori(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "kategori")
	if !ok {
		return nil
	}
	var payload models.Kategori
	if !parseBody(c, &payload) {
		return nil
	}
	payload.Nama = strings.TrimSpace(payload.Nama)
	if payload.Nama == "" {
		return badRequest(c, "Kategori nama is required")
	}
	if err := h.kategoriService.Update(id, &payload); err != nil {
		return handleLookupError(c, err, "Kategori not found", "failed to update kategori")
	}
	payload.ID = id
	return c.JSON(payload)
}

func (h *KategoriHandler) DeleteKategori(c *fiber.Ctx) error {
	id, ok := parsePositiveID(c, "kategori")
	if !ok {
		return nil
	}
	if err := h.kategoriService.Delete(id); err != nil {
		return handleLookupError(c, err, "Kategori not found", "failed to delete kategori")
	}
	return c.JSON(fiber.Map{"message": "Kategori deleted"})
}

func parseKategoriFilter(c *fiber.Ctx) (service.KategoriFilter, bool, error) {
	nama, page, pageSize, hasFilter, err := parseNamaPaginationQuery(c)
	if err != nil {
		return service.KategoriFilter{}, false, err
	}
	return service.KategoriFilter{
		Nama:     nama,
		Page:     page,
		PageSize: pageSize,
	}, hasFilter, nil
}
