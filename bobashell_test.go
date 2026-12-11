package bobashell

import (
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

func TestSplit(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"   ", nil},
		{"echo hi", []string{"echo", "hi"}},
		{"  echo   a  b ", []string{"echo", "a", "b"}},
		{`echo "a b" 'c d'`, []string{"echo", "a b", "c d"}},
		{`echo a\ b`, []string{"echo", "a b"}},
		{`echo "say \"hi\""`, []string{"echo", `say "hi"`}},
		{`echo 'it\s'`, []string{"echo", `it\s`}},
		{`echo "a\nb"`, []string{"echo", `a\nb`}},
		{`echo ""`, []string{"echo", ""}},
		{`a"b"c`, []string{"abc"}},
	}
	for _, tt := range tests {
		got, err := Split(tt.in)
		if err != nil {
			t.Errorf("Split(%q) error: %v", tt.in, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Split(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
	for _, bad := range []string{`echo "a`, `echo 'a`, `echo a\`} {
		if _, err := Split(bad); err == nil {
			t.Errorf("Split(%q) should fail", bad)
		}
	}
}

// harness drives a Model the way a tea.Program would, running commands
// synchronously. Commands that take longer than a short timeout (ticks,
// cursor blinks) are dropped.
type harness struct {
	t    *testing.T
	m    *Model
	quit bool
}

func newHarness(t *testing.T, sh *Shell) *harness {
	h := &harness{t: t, m: sh.Model(WithPrompt(func(s State) string { return s.Path + " $ " }))}
	h.run(h.m.Init())
	h.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	return h
}

func (h *harness) send(msg tea.Msg) {
	_, cmd := h.m.Update(msg)
	h.run(cmd)
}

func (h *harness) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-ch:
	case <-time.After(50 * time.Millisecond):
		return
	}
	switch msg := msg.(type) {
	case nil:
	case tea.QuitMsg:
		h.quit = true
	case tea.BatchMsg:
		for _, c := range msg {
			h.run(c)
		}
	default:
		v := reflect.ValueOf(msg)
		if v.Kind() == reflect.Slice && v.Type().Elem() == cmdType {
			for i := range v.Len() {
				h.run(v.Index(i).Interface().(tea.Cmd))
			}
			return
		}
		h.send(msg)
	}
}

func (h *harness) typeLine(s string) {
	for _, r := range s {
		h.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	h.key(tea.KeyEnter)
}

func (h *harness) key(code rune) { h.send(tea.KeyPressMsg{Code: code}) }

func (h *harness) screen() string { return stripANSI(h.m.render()) }

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && (s[i] < 0x40 || s[i] > 0x7e) {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func echoCommand() *cobra.Command {
	var upper bool
	c := &cobra.Command{
		Use:   "echo",
		Short: "Print arguments",
		RunE: func(cmd *cobra.Command, args []string) error {
			s := strings.Join(args, " ")
			if upper {
				s = strings.ToUpper(s)
			}
			cmd.Println(s)
			return nil
		},
	}
	c.Flags().BoolVarP(&upper, "upper", "u", false, "")
	return c
}

func TestRunsCommands(t *testing.T) {
	sh := New()
	sh.AddCommand(echoCommand)
	h := newHarness(t, sh)

	h.typeLine(`echo -u "hello world"`)
	h.typeLine("echo again")
	h.typeLine("nope")

	got := h.screen()
	for _, want := range []string{
		`~ $ echo -u "hello world"` + "\nHELLO WORLD",
		"~ $ echo again\nagain", // flag did not leak into the second run
		"~ $ nope\nerror: command not found: nope",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("screen missing %q:\n%s", want, got)
		}
	}
}

func TestStateAndValues(t *testing.T) {
	sh := New()
	sh.AddCommand(func() *cobra.Command {
		return &cobra.Command{Use: "cd", RunE: func(cmd *cobra.Command, args []string) error {
			s := From(cmd)
			s.State.Path = args[0]
			s.Values["visits"], _ = s.Values["visits"].(int)
			s.Values["visits"] = s.Values["visits"].(int) + 1
			cmd.Println("visits:", s.Values["visits"])
			return nil
		}}
	})
	h := newHarness(t, sh)
	h.typeLine("cd /tmp")
	h.typeLine("cd /etc")
	got := h.screen()
	for _, want := range []string{"~ $ cd /tmp", "/tmp $ cd /etc", "visits: 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("screen missing %q:\n%s", want, got)
		}
	}
	if h.m.State().Path != "/etc" {
		t.Errorf("path = %q", h.m.State().Path)
	}
}

func TestHistoryAndClear(t *testing.T) {
	sh := New()
	sh.AddCommand(echoCommand)
	h := newHarness(t, sh)
	h.typeLine("echo one")
	h.typeLine("echo two")

	h.key(tea.KeyUp)
	h.key(tea.KeyUp)
	if v := h.m.input.Value(); v != "echo one" {
		t.Errorf("after up up: %q", v)
	}
	h.key(tea.KeyDown)
	h.key(tea.KeyDown)
	if v := h.m.input.Value(); v != "" {
		t.Errorf("after down down: %q", v)
	}

	h.typeLine("history")
	if got := h.screen(); !strings.Contains(got, "2  echo two") || !strings.Contains(got, "3  history") {
		t.Errorf("history output wrong:\n%s", got)
	}

	h.typeLine("clear")
	if got := strings.TrimSpace(h.screen()); got != "~ $" {
		t.Errorf("after clear: %q", got)
	}
}

func TestExit(t *testing.T) {
	h := newHarness(t, New())
	h.typeLine("exit")
	if !h.quit {
		t.Error("exit did not quit")
	}
}

type counter struct{ n int }

func (c counter) Init() tea.Cmd { return nil }
func (c counter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "+":
			c.n++
		case "q":
			return c, tea.Batch(nil, tea.Quit)
		}
	}
	return c, nil
}
func (c counter) View() tea.View { return tea.NewView("count=" + strings.Repeat("|", c.n)) }

func TestAttachedModel(t *testing.T) {
	sh := New()
	sh.AddCommand(func() *cobra.Command {
		return &cobra.Command{Use: "counter", RunE: func(cmd *cobra.Command, _ []string) error {
			From(cmd).Attach(counter{})
			return nil
		}}
	})
	h := newHarness(t, sh)
	h.typeLine("counter")
	if !h.m.attached() {
		t.Fatal("model not attached")
	}
	h.typeLine("++") // keys go to the model; enter is ignored by it
	if got := h.screen(); !strings.Contains(got, "count=||") || strings.HasSuffix(strings.TrimSpace(got), "$") {
		t.Errorf("attached view wrong:\n%s", got)
	}
	h.send(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if h.quit {
		t.Fatal("tea.Quit from attached model quit the program")
	}
	if h.m.attached() {
		t.Fatal("model still attached after quit")
	}
	h.typeLine("help")
	got := h.screen()
	if !strings.Contains(got, "count=||\n~ $ help") || !strings.Contains(got, "counter") {
		t.Errorf("after detach:\n%s", got)
	}
}

func TestInterrupt(t *testing.T) {
	block := make(chan struct{})
	sh := New()
	sh.AddCommand(func() *cobra.Command {
		return &cobra.Command{Use: "wait", RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Println("waiting")
			<-cmd.Context().Done()
			close(block)
			return nil
		}}
	})
	h := newHarness(t, sh)
	h.typeLine("wait")
	if h.m.active == nil {
		t.Fatal("command not running")
	}
	h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	select {
	case <-block:
	case <-time.After(time.Second):
		t.Fatal("context not cancelled")
	}
	if h.m.active != nil {
		t.Fatal("still running after ctrl+c")
	}
	if got := h.screen(); !strings.Contains(got, "~ $ wait^C\nwaiting\n~ $") {
		t.Errorf("screen:\n%s", got)
	}
}

func TestSuggestionsFromValues(t *testing.T) {
	sh := New(WithSuggestions(func(values map[string]any) []string {
		hosts, _ := values["hosts"].([]string)
		out := make([]string, 0, len(hosts))
		for _, h := range hosts {
			out = append(out, "ssh "+h)
		}
		return out
	}))
	sh.AddCommand(echoCommand, func() *cobra.Command {
		return &cobra.Command{Use: "scan", RunE: func(cmd *cobra.Command, _ []string) error {
			From(cmd).Values["hosts"] = []string{"pc-1", "pc-2"}
			return nil
		}}
	})
	h := newHarness(t, sh)

	has := func(s string) bool {
		for _, got := range h.m.input.AvailableSuggestions() {
			if got == s {
				return true
			}
		}
		return false
	}
	if !has("echo") || has("ssh pc-1") {
		t.Fatalf("before scan, suggestions = %q", h.m.input.AvailableSuggestions())
	}
	h.typeLine("scan")
	if !has("echo") || !has("ssh pc-1") || !has("ssh pc-2") {
		t.Fatalf("after scan, suggestions = %q", h.m.input.AvailableSuggestions())
	}
}
