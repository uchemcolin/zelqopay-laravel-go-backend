// CORS origins come from CORS_ALLOWED_ORIGINS. Native Flutter calls send no Origin header.
package support

import (
	"os"
	"strings"
)

const defaultCORSAllowedOrigins = "http://localhost:3000,http://127.0.0.1:3000,http://localhost:3001,http://127.0.0.1:3001,http://localhost:3100,http://127.0.0.1:3100"

// CORSAllowedOrigins returns the unique browser origins allowed to call the API.
func CORSAllowedOrigins() []string {
	raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if raw == "" {
		raw = corsOriginsFromDotEnv()
	}
	if raw == "" {
		raw = defaultCORSAllowedOrigins
	}

	origins := make([]string, 0)
	seen := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		if _, exists := seen[origin]; exists {
			continue
		}
		seen[origin] = struct{}{}
		origins = append(origins, origin)
	}
	if len(origins) == 0 {
		return strings.Split(defaultCORSAllowedOrigins, ",")
	}

	return origins
}

func corsOriginsFromDotEnv() string {
	body, err := os.ReadFile(".env")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != "CORS_ALLOWED_ORIGINS" {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `"'`)
	}

	return ""
}
