// Inspire is the sample console command that prints a quote.
package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/inspiring"
)

// Inspire prints an inspiring quote.
type Inspire struct{}

// Name returns the console command name.
func (*Inspire) Name() string        { return "inspire" }
// Description returns the console command help text.
func (*Inspire) Description() string { return "Display an inspiring quote" }

// Run prints one inspiring quote.
func (*Inspire) Run(ctx context.Context, c *console.Console) error {
	c.Line(inspiring.Quote())

	return nil
}
