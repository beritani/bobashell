package bobashell

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Model is a terminal. It implements tea.Model; create one with Shell.Model.
type Model struct {
	cfg      config
	commands map[string]Factory
	infos    []CommandInfo
	names    []string // command names and aliases, the base suggestions
	state    State
	values   map[string]any

	input    textinput.Model
	viewport viewport.Model
	width    int
	height   int
	ready    bool

	entries []*entry
	active  *entry // the entry that is running or attached, if any
	nextID  int

	history []string
	histPos int    // index into history while browsing; len(history) when not
	draft   string // what was typed before browsing history
}

// entry is one command line and everything it printed.
type entry struct {
	id     int
	prompt string // prompt as it looked when the line was entered
	line   string
	out    *syncBuffer
	err    error
	note   string // e.g. "^C"

	running bool
	cancel  context.CancelFunc
	model   tea.Model // attached model, while live
	frozen  string    // the attached model's last view
}

type commandDoneMsg struct {
	id      int
	err     error
	session *Session
}

type tickMsg struct{ id int }

type modelDoneMsg struct{ id int }

func newModel(cfg config, commands map[string]Factory, infos []CommandInfo) *Model {
	in := textinput.New()
	in.ShowSuggestions = true
	in.KeyMap.NextSuggestion.SetKeys("ctrl+n")
	in.KeyMap.PrevSuggestion.SetKeys("ctrl+p")
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}

	m := &Model{
		cfg:      cfg,
		commands: commands,
		infos:    infos,
		names:    names,
		state:    cfg.state,
		values:   map[string]any{},
		input:    in,
	}
	m.setPrompt()
	m.setSuggestions()
	return m
}

// setSuggestions sets the input's suggestions: the command names, plus any
// from the WithSuggestions function.
func (m *Model) setSuggestions() {
	if m.cfg.suggest == nil {
		m.input.SetSuggestions(m.names)
		return
	}
	extra := m.cfg.suggest(m.values)
	m.input.SetSuggestions(append(append(make([]string, 0, len(m.names)+len(extra)), m.names...), extra...))
}

// State returns the terminal's current state.
func (m *Model) State() State { return m.state }

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return m.input.Focus()
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.refresh()
	return m, cmd
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		if m.attached() {
			return m.forward(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		}
		return nil

	case tea.MouseWheelMsg:
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return cmd

	case commandDoneMsg:
		return m.finishCommand(msg)

	case tickMsg:
		if m.active != nil && m.active.id == msg.id && m.active.running {
			return tick(msg.id)
		}
		return nil

	case modelDoneMsg:
		if m.attached() && m.active.id == msg.id {
			m.detach()
			return m.input.Focus()
		}
		return nil

	case DoneMsg:
		if m.attached() {
			m.detach()
			return m.input.Focus()
		}
		return nil

	case ClearMsg:
		m.entries = nil
		if m.active != nil {
			m.entries = append(m.entries, m.active)
		}
		return nil

	case ExitMsg:
		return tea.Quit

	case tea.KeyPressMsg:
		if s := msg.String(); s == "pgup" || s == "pgdown" {
			if s == "pgup" {
				m.viewport.PageUp()
			} else {
				m.viewport.PageDown()
			}
			return nil
		}
		m.viewport.GotoBottom()
		switch {
		case m.attached():
			return m.forward(msg)
		case m.active != nil: // a command is running
			if msg.String() == "ctrl+c" {
				m.interrupt()
				return m.input.Focus()
			}
			return nil
		default:
			return m.handleKey(msg)
		}
	}

	if m.attached() {
		return m.forward(msg)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		return m.submit()
	case "ctrl+c":
		m.entries = append(m.entries, &entry{prompt: m.prompt(), line: m.input.Value(), note: "^C"})
		m.resetInput()
		return nil
	case "ctrl+d":
		if m.input.Value() == "" {
			return tea.Quit
		}
	case "ctrl+l":
		m.entries = nil
		return nil
	case "up":
		m.browseHistory(-1)
		return nil
	case "down":
		m.browseHistory(1)
		return nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *Model) browseHistory(delta int) {
	pos := m.histPos + delta
	if pos < 0 || pos > len(m.history) {
		return
	}
	if m.histPos == len(m.history) {
		m.draft = m.input.Value()
	}
	m.histPos = pos
	if pos == len(m.history) {
		m.input.SetValue(m.draft)
	} else {
		m.input.SetValue(m.history[pos])
	}
	m.input.CursorEnd()
}

func (m *Model) resetInput() {
	m.input.SetValue("")
	m.histPos = len(m.history)
	m.draft = ""
}

// submit runs the line in the input.
func (m *Model) submit() tea.Cmd {
	line := m.input.Value()
	e := &entry{id: m.nextID, prompt: m.prompt(), line: line, out: &syncBuffer{}}
	m.nextID++
	m.entries = append(m.entries, e)
	if strings.TrimSpace(line) != "" && (len(m.history) == 0 || m.history[len(m.history)-1] != line) {
		m.history = append(m.history, line)
	}
	m.resetInput()

	args, err := Split(line)
	if err != nil {
		e.err = err
		return nil
	}
	if len(args) == 0 {
		return nil
	}
	factory, ok := m.commands[args[0]]
	if !ok {
		e.err = fmt.Errorf("command not found: %s", args[0])
		return nil
	}

	session := &Session{
		State:    m.state,
		Values:   m.values,
		commands: m.infos,
		history:  append([]string(nil), m.history...),
	}
	ctx, cancel := context.WithCancel(context.Background())
	ctx = withSession(ctx, session)
	e.running, e.cancel = true, cancel
	m.active = e
	m.input.Blur()

	id := e.id
	run := func() (msg tea.Msg) {
		defer func() {
			if r := recover(); r != nil {
				msg = commandDoneMsg{id: id, err: fmt.Errorf("panic: %v", r), session: session}
			}
		}()
		c := factory()
		c.SetArgs(append([]string{}, args[1:]...))
		c.SetIn(strings.NewReader(""))
		c.SetOut(e.out)
		c.SetErr(e.out)
		c.SilenceErrors = true
		c.SilenceUsage = true
		c.CompletionOptions.DisableDefaultCmd = true
		err := c.ExecuteContext(ctx)
		return commandDoneMsg{id: id, err: err, session: session}
	}
	return tea.Batch(run, tick(id))
}

func (m *Model) finishCommand(msg commandDoneMsg) tea.Cmd {
	e := m.active
	if e == nil || e.id != msg.id {
		return nil // interrupted
	}
	e.running = false
	e.cancel()
	e.err = msg.err
	s := msg.session
	m.state = s.State
	m.setPrompt()
	if m.cfg.suggest != nil {
		m.setSuggestions() // the command may have changed Values
	}

	cmds := []tea.Cmd{}
	if s.model != nil && msg.err == nil {
		e.model = s.model
		id := e.id
		cmds = append(cmds,
			wrapCmd(e.model.Init(), id),
			m.forward(tea.WindowSizeMsg{Width: m.width, Height: m.height}),
		)
	} else {
		m.active = nil
		cmds = append(cmds, m.input.Focus())
	}
	// Run the session's commands after the ones above, so a Clear from the
	// command sees the entry already finished.
	cmds = append(cmds, tea.Sequence(s.after...))
	return tea.Batch(cmds...)
}

func (m *Model) interrupt() {
	e := m.active
	e.cancel()
	e.running = false
	e.note = "^C"
	m.active = nil
}

func (m *Model) attached() bool { return m.active != nil && m.active.model != nil }

func (m *Model) forward(msg tea.Msg) tea.Cmd {
	e := m.active
	var cmd tea.Cmd
	e.model, cmd = e.model.Update(msg)
	return wrapCmd(cmd, e.id)
}

func (m *Model) detach() {
	e := m.active
	e.frozen = e.model.View().Content
	e.model = nil
	m.active = nil
}

func tick(id int) tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{id} })
}

// wrapCmd turns tea.Quit from an attached model into "end this model"
// instead of "quit the program".
func wrapCmd(cmd tea.Cmd, id int) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg { return wrapMsg(cmd(), id) }
}

var cmdType = reflect.TypeOf((tea.Cmd)(nil))

func wrapMsg(msg tea.Msg, id int) tea.Msg {
	switch msg := msg.(type) {
	case tea.QuitMsg, tea.InterruptMsg:
		return modelDoneMsg{id}
	case tea.BatchMsg:
		out := make(tea.BatchMsg, len(msg))
		for i, c := range msg {
			out[i] = wrapCmd(c, id)
		}
		return out
	}
	// tea.Sequence produces an unexported []tea.Cmd type; rebuild it so
	// its commands are wrapped too.
	v := reflect.ValueOf(msg)
	if v.IsValid() && v.Kind() == reflect.Slice && v.Type().Elem() == cmdType {
		cmds := make([]tea.Cmd, v.Len())
		for i := range cmds {
			cmds[i] = wrapCmd(v.Index(i).Interface().(tea.Cmd), id)
		}
		if seq := tea.Sequence(cmds...); seq != nil {
			return seq()
		}
		return nil
	}
	return msg
}

// --- rendering ---

func (m *Model) prompt() string { return m.cfg.prompt(m.state) }

func (m *Model) setPrompt() {
	p := m.prompt()
	if i := strings.LastIndex(p, "\n"); i >= 0 {
		p = p[i+1:]
	}
	m.input.Prompt = p
	m.sizeInput()
}

func (m *Model) sizeInput() {
	if m.width > 0 {
		m.input.SetWidth(max(1, m.width-lipgloss.Width(m.input.Prompt)-1))
	}
}

func (m *Model) resize(w, h int) {
	m.width, m.height = w, h
	if !m.ready {
		m.viewport = viewport.New(viewport.WithWidth(w), viewport.WithHeight(h))
		m.viewport.SoftWrap = true
		m.viewport.MouseWheelEnabled = true
		m.ready = true
	} else {
		m.viewport.SetWidth(w)
		m.viewport.SetHeight(h)
	}
	m.sizeInput()
}

func (m *Model) refresh() {
	if !m.ready {
		return
	}
	follow := m.viewport.AtBottom()
	m.viewport.SetContent(m.render())
	if follow {
		m.viewport.GotoBottom()
	}
}

func (m *Model) render() string {
	var parts []string
	if m.cfg.welcome != "" {
		parts = append(parts, m.cfg.welcome)
	}
	for _, e := range m.entries {
		parts = append(parts, e.render())
	}
	if m.active == nil {
		p := m.prompt()
		if i := strings.LastIndex(p, "\n"); i >= 0 {
			parts = append(parts, p[:i])
		}
		parts = append(parts, m.input.View())
	}
	return strings.Join(parts, "\n")
}

func (e *entry) render() string {
	var b strings.Builder
	b.WriteString(e.prompt)
	b.WriteString(e.line)
	if e.note != "" {
		b.WriteString(dimStyle.Render(e.note))
	}
	if e.out != nil {
		if out := strings.TrimRight(e.out.String(), "\n"); out != "" {
			b.WriteString("\n")
			b.WriteString(strings.ReplaceAll(out, "\t", "    "))
		}
	}
	view := e.frozen
	if e.model != nil {
		view = e.model.View().Content
	}
	if view != "" {
		b.WriteString("\n")
		b.WriteString(view)
	}
	if e.err != nil {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render("error: " + e.err.Error()))
	}
	return b.String()
}

// View implements tea.Model.
func (m *Model) View() tea.View {
	var v tea.View
	v.AltScreen = true
	if m.cfg.mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	if !m.ready {
		v.SetContent("")
		return v
	}
	v.SetContent(m.viewport.View())
	return v
}

// syncBuffer is written by a command's goroutine and read by the renderer.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
