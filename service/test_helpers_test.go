package service

import (
	"fmt"
	"strings"
)

func ptr[T any](v T) *T {
	return &v
}

func paginate[T any](items []T, page, pageSize int) ([]T, error) {
	if page < 0 || pageSize < 0 {
		return nil, fmt.Errorf("page and page size must not be negative")
	}
	if pageSize == 0 {
		return items, nil
	}
	if page == 0 {
		page = 1
	}
	start := (page - 1) * pageSize
	if start >= len(items) {
		return []T{}, nil
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], nil
}

func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
