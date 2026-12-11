package bobashell

import "charm.land/lipgloss/v2"

// State is the part of a terminal that commands can read and change.
type State struct {
	User string
	Host string
	Path string
}

// PromptFunc renders the prompt from the current state. The last line of the
// result is shown in front of the cursor; any lines before it are shown
// above the input.
type PromptFunc func(State) string

// SuggestFunc returns extra input suggestions, as whole lines such as
// "connect pc-1", from the terminal's Values (see Session.Values). The input
// suggests a line once what has been typed is a prefix of it.
type SuggestFunc func(values map[string]any) []string

// Option configures a Shell or a single terminal.
type Option func(*config)

type config struct {
	state    State
	prompt   PromptFunc
	welcome  string
	builtins bool
	mouse    bool
	suggest  SuggestFunc
}

func defaultConfig() config {
	return config{
		state:    State{User: "user", Host: "localhost", Path: "~"},
		prompt:   DefaultPrompt,
		builtins: true,
		mouse:    true,
	}
}

// WithUser sets the user name shown in the prompt.
func WithUser(user string) Option { return func(c *config) { c.state.User = user } }

// WithHost sets the host name shown in the prompt.
func WithHost(host string) Option { return func(c *config) { c.state.Host = host } }

// WithPath sets the starting working directory shown in the prompt.
func WithPath(path string) Option { return func(c *config) { c.state.Path = path } }

// WithPrompt replaces the prompt renderer.
func WithPrompt(fn PromptFunc) Option { return func(c *config) { c.prompt = fn } }

// WithWelcome sets text shown at the top of a new terminal.
func WithWelcome(text string) Option { return func(c *config) { c.welcome = text } }

// WithoutBuiltins skips registering help, clear, history and exit.
func WithoutBuiltins() Option { return func(c *config) { c.builtins = false } }

// WithSuggestions adds suggestions to the command names. fn runs when the
// terminal starts and again after every command, so suggestions can follow
// what commands store in Session.Values.
func WithSuggestions(fn SuggestFunc) Option { return func(c *config) { c.suggest = fn } }

// WithMouse turns mouse-wheel scrolling on or off (on by default). While it is
// on, most terminals need shift+drag to select text.
func WithMouse(on bool) Option { return func(c *config) { c.mouse = on } }

var (
	userStyle   = lipgloss.NewStyle().Foreground(lipgloss.Blue)
	hostStyle   = lipgloss.NewStyle().Foreground(lipgloss.Green)
	pathStyle   = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	symbolStyle = lipgloss.NewStyle().Foreground(lipgloss.Magenta)
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Red)
	dimStyle    = lipgloss.NewStyle().Faint(true)
)

// DefaultPrompt renders
//
//	user@host: ~
//	❯
func DefaultPrompt(s State) string {
	return userStyle.Render(s.User) + "@" + hostStyle.Render(s.Host) + ": " +
		pathStyle.Render(s.Path) + "\n" + symbolStyle.Render("❯") + " "
}
