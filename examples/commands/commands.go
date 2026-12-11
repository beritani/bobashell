// Package commands holds the example commands shared by the examples.
package commands

import (
	"fmt"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/beritani/bobashell"
	"github.com/spf13/cobra"
)

// All returns every example command.
func All() []bobashell.Factory {
	return []bobashell.Factory{Greet, Cd, Pwd, Count, Picker}
}

// Greet shows plain output and flags.
func Greet() *cobra.Command {
	var shout bool
	c := &cobra.Command{
		Use:   "greet [name...]",
		Short: "Say hello",
		RunE: func(cmd *cobra.Command, args []string) error {
			name := "world"
			if len(args) > 0 {
				name = strings.Join(args, " ")
			}
			msg := "hello, " + name
			if shout {
				msg = strings.ToUpper(msg) + "!"
			}
			cmd.Println(msg)
			return nil
		},
	}
	c.Flags().BoolVarP(&shout, "shout", "s", false, "shout the greeting")
	return c
}

// Cd shows changing the terminal's state.
func Cd() *cobra.Command {
	return &cobra.Command{
		Use:   "cd [dir]",
		Short: "Change directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := bobashell.From(cmd)
			dir := "~"
			if len(args) == 1 {
				dir = args[0]
			}
			switch {
			case dir == "~" || strings.HasPrefix(dir, "/"):
				s.State.Path = path.Clean(dir)
			default:
				s.State.Path = path.Join(s.State.Path, dir)
			}
			return nil
		},
	}
}

// Pwd prints the current directory.
func Pwd() *cobra.Command {
	return &cobra.Command{
		Use:   "pwd",
		Short: "Print the current directory",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Println(bobashell.From(cmd).State.Path)
			return nil
		},
	}
}

// Count shows a slow command that streams output and stops on ctrl+c.
func Count() *cobra.Command {
	var n int
	c := &cobra.Command{
		Use:   "count",
		Short: "Count slowly (ctrl+c to stop)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			for i := 1; i <= n; i++ {
				select {
				case <-cmd.Context().Done():
					return nil
				case <-time.After(300 * time.Millisecond):
					cmd.Println(i)
				}
			}
			return nil
		},
	}
	c.Flags().IntVarP(&n, "to", "n", 10, "number to count to")
	return c
}

// Picker shows a command that hands the screen to a Bubble Tea model.
func Picker() *cobra.Command {
	return &cobra.Command{
		Use:   "pick",
		Short: "Pick a flavour (interactive)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Println("Pick a flavour with ↑/↓ and enter, or esc to cancel.")
			bobashell.From(cmd).Attach(picker{options: []string{"taro", "matcha", "brown sugar", "mango"}})
			return nil
		},
	}
}

type picker struct {
	options []string
	cursor  int
	chosen  string
	done    bool
}

func (p picker) Init() tea.Cmd { return nil }

func (p picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "up", "k":
			p.cursor = (p.cursor + len(p.options) - 1) % len(p.options)
		case "down", "j":
			p.cursor = (p.cursor + 1) % len(p.options)
		case "enter":
			p.chosen, p.done = p.options[p.cursor], true
			return p, tea.Quit // ends this model, not the terminal
		case "esc", "ctrl+c", "q":
			p.done = true
			return p, tea.Quit
		}
	}
	return p, nil
}

var selected = lipgloss.NewStyle().Foreground(lipgloss.Magenta).Bold(true)

func (p picker) View() tea.View {
	if p.done {
		if p.chosen == "" {
			return tea.NewView("cancelled")
		}
		return tea.NewView(fmt.Sprintf("one %s boba coming up 🧋", p.chosen))
	}
	var b strings.Builder
	for i, o := range p.options {
		if i == p.cursor {
			b.WriteString(selected.Render("› " + o))
		} else {
			b.WriteString("  " + o)
		}
		if i < len(p.options)-1 {
			b.WriteString("\n")
		}
	}
	return tea.NewView(b.String())
}
