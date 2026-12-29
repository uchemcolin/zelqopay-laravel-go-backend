// Page size defaults to 15 and is capped at 50 so list endpoints cannot dump the whole table.
package support

import "strconv"

// PageSize picks perPage, then limit, then fallback, and caps the result at 50.
func PageSize(perPage, limit, fallback int) int {
	size := perPage
	if size <= 0 {
		size = limit
	}
	if size <= 0 {
		size = fallback
	}
	// Page cap 50: list endpoints cannot dump the whole table.
	if size > 50 {
		return 50
	}
	return size
}

// AtoiDefault parses raw as an int, or returns fallback when raw is empty or invalid.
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
