// Package bobashell is a terminal emulator for Bubble Tea.
//
// You register cobra commands with a Shell, and the Shell gives you a
// tea.Model that looks and behaves like an interactive terminal: a prompt,
// command history, tab completion, scrollback, and commands that can print
// text or take over the screen with their own Bubble Tea model.
//
//	sh := bobashell.New(bobashell.WithUser("sean"), bobashell.WithHost("box"))
//	sh.AddCommand(func() *cobra.Command {
//		return &cobra.Command{
//			Use:   "greet [name]",
//			Short: "Say hello",
//			RunE: func(cmd *cobra.Command, args []string) error {
//				cmd.Println("hello", strings.Join(args, " "))
//				return nil
//			},
//		}
//	})
//	sh.Run()
package bobashell

import (
	"sort"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

// Factory builds a fresh cobra command. The shell calls it once per
// invocation, so flag values never leak from one run into the next.
type Factory func() *cobra.Command

// CommandInfo describes a registered command.
type CommandInfo struct {
	Name    string
	Short   string
	Aliases []string
}

// Shell holds the configuration and the commands of a terminal. One Shell
// can create any number of independent terminals (for example one per SSH
// session) with Model.
type Shell struct {
	cfg      config
	commands map[string]Factory // name and aliases -> factory
	infos    map[string]CommandInfo
}

// New creates a Shell. The builtin commands (help, clear, history, exit) are
// registered unless WithoutBuiltins is given; registering a command with the
// same name replaces a builtin.
func New(opts ...Option) *Shell {
	s := &Shell{
		cfg:      defaultConfig(),
		commands: map[string]Factory{},
		infos:    map[string]CommandInfo{},
	}
	for _, opt := range opts {
		opt(&s.cfg)
	}
	if s.cfg.builtins {
		s.AddCommand(builtins()...)
	}
	return s
}

// AddCommand registers commands. Each factory is called once here to read the
// command's name, short description and aliases. Register all commands
// before calling Model or Run.
func (s *Shell) AddCommand(factories ...Factory) {
	for _, f := range factories {
		c := f()
		info := CommandInfo{Name: c.Name(), Short: c.Short, Aliases: c.Aliases}
		if old, ok := s.infos[info.Name]; ok {
			for _, a := range old.Aliases {
				delete(s.commands, a)
			}
		}
		s.infos[info.Name] = info
		s.commands[info.Name] = f
		for _, a := range info.Aliases {
			s.commands[a] = f
		}
	}
}

// Commands lists the registered commands, sorted by name.
func (s *Shell) Commands() []CommandInfo {
	out := make([]CommandInfo, 0, len(s.infos))
	for _, info := range s.infos {
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Model creates a new, independent terminal. Options given here override the
// Shell's options for this terminal only, which is handy for per-session
// values such as the user name.
func (s *Shell) Model(opts ...Option) *Model {
	cfg := s.cfg
	for _, opt := range opts {
		opt(&cfg)
	}
	commands := make(map[string]Factory, len(s.commands))
	for k, v := range s.commands {
		commands[k] = v
	}
	return newModel(cfg, commands, s.Commands())
}

// Run starts a terminal in the current process and blocks until it exits.
func (s *Shell) Run(opts ...Option) error {
	_, err := tea.NewProgram(s.Model(opts...)).Run()
	return err
}
