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
