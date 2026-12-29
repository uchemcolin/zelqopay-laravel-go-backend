// Rate limits come from env. LOAD_TEST=true raises them so local k6 measures the wallet, not 429s.
package support

import (
	"os"
	"strconv"
	"strings"
)

// RateLimitPerMinute reads envKey, or fallback. LOAD_TEST raises the cap so load tests are not 429-bound.
func RateLimitPerMinute(envKey string, fallback int) int {
	if loadTestEnabled() {
		// LOAD_TEST rate limits: 100_000 per minute so k6 measures wallet throughput.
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
