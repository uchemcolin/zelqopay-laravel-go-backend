package support

import "strconv"

func PageSize(perPage, limit, fallback int) int {
	size := perPage
	if size <= 0 {
		size = limit
	}
	if size <= 0 {
		size = fallback
	}
	if size > 50 {
		return 50
	}
	return size
}

func AtoiDefault(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}
