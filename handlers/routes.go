package handlers

import "github.com/gofiber/fiber/v2"

// RegisterRoutes mounts all /api/v1 endpoints for menu, kategori, and tag menu handlers.
func RegisterRoutes(app *fiber.App, menuHandler *MenuHandler, kategoriHandler *KategoriHandler, tagMenuHandler *TagMenuHandler) {
	api := app.Group("/api/v1")

	menus := api.Group("/menus")
	menus.Post("", menuHandler.CreateMenu)
	menus.Get("", menuHandler.GetAllMenus)
	menus.Get("/:id", menuHandler.GetMenuByID)
	menus.Put("/:id", menuHandler.UpdateMenu)
	menus.Delete("/:id", menuHandler.DeleteMenu)

	kategoris := api.Group("/kategoris")
	kategoris.Post("", kategoriHandler.CreateKategori)
	kategoris.Get("", kategoriHandler.GetAllKategoris)
	kategoris.Get("/:id", kategoriHandler.GetKategoriByID)
	kategoris.Put("/:id", kategoriHandler.UpdateKategori)
	kategoris.Delete("/:id", kategoriHandler.DeleteKategori)

	tags := api.Group("/tags")
	tags.Post("", tagMenuHandler.CreateTagMenu)
	tags.Get("", tagMenuHandler.GetAllTagMenus)
	tags.Get("/:id", tagMenuHandler.GetTagMenuByID)
	tags.Put("/:id", tagMenuHandler.UpdateTagMenu)
	tags.Delete("/:id", tagMenuHandler.DeleteTagMenu)
}
