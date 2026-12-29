// DATABASE_URL is rewritten so Laravel Go and Supabase SSL both work.
package support

import (
	"net/url"
	"os"
	"strings"
)

// NormalizeDatabaseEnv rewrites DATABASE_URL and DOCKER_DATABASE_URL in the process environment.
func NormalizeDatabaseEnv() {
	for _, key := range []string{"DATABASE_URL", "DOCKER_DATABASE_URL"} {
		raw := strings.TrimSpace(os.Getenv(key))
		if raw == "" {
			continue
		}
		os.Setenv(key, NormalizeDatabaseURL(raw))
	}
}

// NormalizeDatabaseURL strips a pasted env prefix, maps postgresql:// to postgres://,
// and adds sslmode=require for Supabase and RDS hosts that omit sslmode.
func NormalizeDatabaseURL(raw string) string {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "DATABASE_URL=")
	value = strings.TrimPrefix(value, "DOCKER_DATABASE_URL=")
	value = strings.TrimSpace(value)

	if strings.HasPrefix(value, "postgresql://") {
		value = "postgres://" + strings.TrimPrefix(value, "postgresql://")
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return value
	}

	query := parsed.Query()
	host := strings.ToLower(parsed.Hostname())
	// DATABASE_URL rewrite for Supabase: hosted Postgres needs sslmode=require.
	if query.Get("sslmode") == "" && (strings.Contains(host, "supabase.") || strings.Contains(host, "rds.amazonaws.com")) {
		query.Set("sslmode", "require")
		parsed.RawQuery = query.Encode()
	}

	return parsed.String()
}
