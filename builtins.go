package bobashell

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func builtins() []Factory {
	return []Factory{HelpCommand, ClearCommand, HistoryCommand, ExitCommand}
}

// HelpCommand lists the terminal's commands.
func HelpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "help",
		Short: "List available commands",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s := From(cmd)
			if s == nil {
				return nil
			}
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "Available commands:")
			for _, c := range s.Commands() {
				name := c.Name
				if len(c.Aliases) > 0 {
					name += " (" + strings.Join(c.Aliases, ", ") + ")"
				}
				fmt.Fprintf(w, "  %s\t%s\n", name, c.Short)
			}
			fmt.Fprintln(w, "\nRun \"<command> --help\" for details.")
			return w.Flush()
		},
	}
}

// ClearCommand clears the scrollback.
func ClearCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "clear",
		Short: "Clear the screen",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if s := From(cmd); s != nil {
				s.Do(Clear)
			}
			return nil
		},
	}
}

// HistoryCommand prints the lines entered so far.
func HistoryCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "history",
		Short: "Show command history",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s := From(cmd)
			if s == nil {
				return nil
			}
			for i, line := range s.History() {
				cmd.Printf("%5d  %s\n", i+1, line)
			}
			return nil
		},
	}
}

// ExitCommand quits the terminal.
func ExitCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "exit",
		Short:   "Exit the terminal",
		Aliases: []string{"quit"},
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if s := From(cmd); s != nil {
				s.Do(Exit)
			}
			return nil
		},
	}
}
