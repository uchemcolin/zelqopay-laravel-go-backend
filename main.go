// Process entrypoint. NormalizeDatabaseEnv runs before Laravel so Supabase URLs boot.
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
	"app/support"
)

func main() {
	support.NormalizeDatabaseEnv()
	laravel.Run(bootstrap.Options())
}
