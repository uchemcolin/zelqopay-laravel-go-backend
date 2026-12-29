// Rate limits come from env. LOAD_TEST=true raises them so local k6 measures the wallet, not 429s.
package support

import (
	"os"
	"strconv"
	"strings"
)

func RateLimitPerMinute(envKey string, fallback int) int {
	if loadTestEnabled() {
		return 100_000
	}
	raw := strings.TrimSpace(os.Getenv(envKey))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func loadTestEnabled() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("LOAD_TEST")))
	return value == "1" || value == "true" || value == "yes"
}
