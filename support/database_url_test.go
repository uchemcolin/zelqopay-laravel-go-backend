package support

import "testing"

func TestNormalizeDatabaseURL(t *testing.T) {
	got := NormalizeDatabaseURL("DATABASE_URL=postgresql://app:secret@aws-1-eu-west-1.pooler.supabase.com:5432/postgres")
	want := "postgres://app:secret@aws-1-eu-west-1.pooler.supabase.com:5432/postgres?sslmode=require"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	local := NormalizeDatabaseURL("postgres://postgres:secret@host.docker.internal:5432/zelqopay?sslmode=disable")
	if local != "postgres://postgres:secret@host.docker.internal:5432/zelqopay?sslmode=disable" {
		t.Fatalf("local url changed: %s", local)
	}
}
