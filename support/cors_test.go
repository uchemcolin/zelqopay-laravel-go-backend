// CORS origin tests live with the support helper.
package support

import (
	"os"
	"slices"
	"testing"
)

// TestCORSAllowedOriginsUsesEnvAndDefaults proves env origins are trimmed and defaults include local Nuxt ports.
func TestCORSAllowedOriginsUsesEnvAndDefaults(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3001, http://127.0.0.1:3001")
	got := CORSAllowedOrigins()
	want := []string{"http://localhost:3001", "http://127.0.0.1:3001"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}

	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	if err := os.Unsetenv("CORS_ALLOWED_ORIGINS"); err != nil {
		t.Fatal(err)
	}
	defaults := CORSAllowedOrigins()
	if !slices.Contains(defaults, "http://localhost:3001") {
		t.Fatalf("default origins missing localhost:3001: %v", defaults)
	}
	if !slices.Contains(defaults, "http://localhost:3100") {
		t.Fatalf("default origins missing localhost:3100: %v", defaults)
	}
}
