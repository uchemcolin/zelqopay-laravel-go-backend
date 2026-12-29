// Commands registers console commands, including load:seed for funded test wallets.
package commands

import laravel "go.laravel.com"

// All is the command list registered with the console.
var All = []laravel.Command{
	&Inspire{},
	&LoadSeed{},
}
