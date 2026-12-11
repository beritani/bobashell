package bobashell

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

// Session is what a running command sees of its terminal. Get it with From.
//
// Commands run on their own goroutine. Changes made to a Session (State,
// Attach, Do) take effect when the command returns.
type Session struct {
	// State is a copy of the terminal's state. Changes are written back
	// when the command returns, e.g. a "cd" command sets State.Path.
	State State

	// Values persists across commands in the same terminal. Use it for
	// per-terminal data such as a logged-in user or an environment.
	Values map[string]any

	commands []CommandInfo
	history  []string
	model    tea.Model
	after    []tea.Cmd
}

type sessionKey struct{}

// From returns the Session of a command run by a bobashell terminal, or nil
// when the command runs some other way (for example from a regular CLI).
func From(cmd *cobra.Command) *Session {
	ctx := cmd.Context()
	if ctx == nil {
		return nil
	}
	s, _ := ctx.Value(sessionKey{}).(*Session)
	return s
}

func withSession(ctx context.Context, s *Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, s)
}

// Commands lists the terminal's commands, sorted by name.
func (s *Session) Commands() []CommandInfo { return s.commands }

// History lists the lines entered so far, oldest first, including the one
// that is running now.
func (s *Session) History() []string { return s.history }

// Attach hands the screen to a Bubble Tea model once the command returns.
// The model is drawn below the command's output and gets all keyboard input
// until it returns tea.Quit (or Done); then the terminal freezes its last
// view in the scrollback and shows the prompt again.
func (s *Session) Attach(m tea.Model) { s.model = m }

// Do runs a Bubble Tea command once the command returns. Use it with Clear,
// Exit or any tea.Cmd such as tea.SetWindowTitle.
func (s *Session) Do(cmd tea.Cmd) { s.after = append(s.after, cmd) }

// ClearMsg clears the terminal's scrollback.
type ClearMsg struct{}

// Clear is a tea.Cmd that clears the terminal's scrollback.
func Clear() tea.Msg { return ClearMsg{} }

// ExitMsg quits the whole terminal program.
type ExitMsg struct{}

// Exit is a tea.Cmd that quits the terminal program. Inside an attached
// model use it instead of tea.Quit, which only ends that model.
func Exit() tea.Msg { return ExitMsg{} }

// DoneMsg ends the attached model and returns to the prompt. tea.Quit does
// the same from inside an attached model.
type DoneMsg struct{}

// Done is a tea.Cmd that ends the attached model.
func Done() tea.Msg { return DoneMsg{} }
