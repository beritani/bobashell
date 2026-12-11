// Command basic runs a bobashell terminal in the current terminal.
package main

import (
	"fmt"
	"os"

	"github.com/beritani/bobashell"
	"github.com/beritani/bobashell/examples/commands"
)

func main() {
	sh := bobashell.New(
		bobashell.WithUser(os.Getenv("USER")),
		bobashell.WithHost("bobashell"),
		bobashell.WithWelcome("Welcome to bobashell! Type \"help\" to see the commands.\n"),
	)
	sh.AddCommand(commands.All()...)

	if err := sh.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
