package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func parsePositiveID(c *fiber.Ctx, resource string) (int, bool) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		_ = c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("Invalid %s ID", resource),
		})
		return 0, false
	}
	return id, true
}

func parseBody(c *fiber.Ctx, dst any) bool {
	if err := c.BodyParser(dst); err != nil {
		_ = c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
		return false
	}
	return true
}

func badRequest(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusBadRequest).JSON(fiber.Map{
		"error": message,
	})
}

func handleLookupError(c *fiber.Ctx, err error, notFoundMessage, internalPrefix string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": notFoundMessage,
		})
	}
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
		"error": fmt.Sprintf("%s: %v", internalPrefix, err),
	})
}

func internalError(c *fiber.Ctx, prefix string, err error) error {
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
		"error": fmt.Sprintf("%s: %v", prefix, err),
	})
}

func parseOptionalIntQuery(c *fiber.Ctx, key string) (*int, bool, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil, false, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return nil, true, fmt.Errorf("invalid %s query parameter", key)
	}
	return &val, true, nil
}

func parseOptionalFloatQuery(c *fiber.Ctx, key string) (*float64, bool, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil, false, nil
	}
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, true, fmt.Errorf("invalid %s query parameter", key)
	}
	return &val, true, nil
}

func parseOptionalBoolQuery(c *fiber.Ctx, key string) (*bool, bool, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil, false, nil
	}
	val, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, true, fmt.Errorf("invalid %s query parameter", key)
	}
	return &val, true, nil
}

func parsePaginationQuery(c *fiber.Ctx) (page int, pageSize int, hasPagination bool, err error) {
	p, hasPage, err := parseOptionalIntQuery(c, "page")
	if err != nil {
		return 0, 0, false, err
	}
	ps, hasPageSize, err := parseOptionalIntQuery(c, "page_size")
	if err != nil {
		return 0, 0, false, err
	}
	if hasPage {
		if *p < 0 {
			return 0, 0, true, fmt.Errorf("page must not be negative")
		}
		page = *p
	}
	if hasPageSize {
		if *ps < 0 {
			return 0, 0, true, fmt.Errorf("page_size must not be negative")
		}
		pageSize = *ps
	}
	return page, pageSize, hasPage || hasPageSize, nil
}

func parseNamaPaginationQuery(c *fiber.Ctx) (nama string, page int, pageSize int, hasFilter bool, err error) {
	if rawNama := strings.TrimSpace(c.Query("nama")); rawNama != "" {
		nama = rawNama
		hasFilter = true
	}

	page, pageSize, hasPagination, err := parsePaginationQuery(c)
	if err != nil {
		return "", 0, 0, false, err
	}
	if hasPagination {
		hasFilter = true
	}
	return nama, page, pageSize, hasFilter, nil
}
