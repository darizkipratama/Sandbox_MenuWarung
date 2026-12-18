package handlers

import (
	"fmt"
	"net/http"

	models "menu_cli/model"

	"github.com/gofiber/fiber/v2"
)

type MenuService interface {
	GetAll() ([]models.MenuWarung, error)
	GetByID(id int) (*models.MenuWarung, error)
}

type MenuHandler struct {
	menuService MenuService
}

func NewMenuHandler(menuService MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

func (h *MenuHandler) GetAllMenus(c *fiber.Ctx) error {
	menus, err := h.menuService.GetAll()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("failed to get menus: %v", err),
		})
	}
	return c.JSON(menus)
}

func (h *MenuHandler) GetMenuByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid menu ID",
		})
	}
	menu, err := h.menuService.GetByID(id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Menu not found",
		})
	}
	return c.JSON(menu)

}
