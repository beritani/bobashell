<p align="center">
  <img src="assets/logo.svg" alt="bobashell" width="420">
</p>

# bobashell

A terminal emulator for [Bubble Tea](https://github.com/charmbracelet/bubbletea).
Register [cobra](https://github.com/spf13/cobra) commands, and bobashell gives
you a `tea.Model` that behaves like an interactive shell: a prompt, history,
tab completion, scrollback, streaming output, ctrl+c, and commands that can
take over the screen with their own Bubble Tea model. Run it locally or serve
it over SSH with [Wish](https://github.com/charmbracelet/wish).

![bobashell demo](assets/demo.gif)

```go
sh := bobashell.New(
	bobashell.WithUser("sean"),
	bobashell.WithHost("bobashell"),
	bobashell.WithWelcome("Type \"help\" to get started.\n"),
)

sh.AddCommand(func() *cobra.Command {
	return &cobra.Command{
		Use:   "greet [name]",
		Short: "Say hello",
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("hello", strings.Join(args, " "))
			return nil
		},
	}
})

sh.Run() // or tea.NewProgram(sh.Model()).Run()
```

## Commands

A command is a `func() *cobra.Command`. The shell builds a fresh command for
every run, so flags never carry over between runs. Everything cobra offers
works: flags, args validation, subcommands, `--help`.

- **Output**: write to `cmd.OutOrStdout()` (or `cmd.Println`). Output shows
  while the command runs.
- **Cancel**: commands run on their own goroutine; ctrl+c cancels
  `cmd.Context()`.
- **Errors**: a returned error is shown in red under the output.

### The session

`bobashell.From(cmd)` returns the `*Session` of the terminal running the
command (nil outside bobashell, so the same command can also be used in a
normal CLI).

```go
s := bobashell.From(cmd)
s.State.Path = "/tmp"        // State (User, Host, Path) is written back when the command returns
s.Values["token"] = "abc"    // per-terminal storage that persists across commands
s.History()                  // lines entered so far
s.Commands()                 // registered commands
s.Do(bobashell.Clear)        // run a tea.Cmd after the command returns
s.Do(bobashell.Exit)
s.Attach(myModel)            // hand the screen to a Bubble Tea model
```

### Interactive commands

`Attach` shows a Bubble Tea model below the command's output and sends it all
input. When the model returns `tea.Quit` (or `bobashell.Done`), the model ends
instead of the program, its last view stays in the scrollback, and the prompt
comes back. To quit the whole program from inside it, return `bobashell.Exit`.

## Builtins

`help`, `clear`, `history` and `exit` (alias `quit`) are registered by
default. Register a command with the same name to replace one, or pass
`WithoutBuiltins()`.

## Keys

| Key | Action |
| --- | --- |
| enter | run the line |
| ↑ / ↓ | history |
| tab | accept the suggested command name |
| ctrl+c | cancel the running command, or discard the line |
| ctrl+d | exit on an empty line |
| ctrl+l | clear the screen |
| pgup / pgdown, mouse wheel | scroll |

## Options

`WithUser`, `WithHost`, `WithPath`, `WithPrompt`, `WithWelcome`,
`WithoutBuiltins`, `WithMouse`, `WithSuggestions`. Pass options to `New` for every terminal, or
to `Model`/`Run` for one terminal, e.g. the SSH user's name per session.

`WithPrompt(func(State) string)` renders the prompt: the last line goes in
front of the cursor, earlier lines go above it.

`WithSuggestions(func(values map[string]any) []string)` adds whole-line
suggestions, such as `"connect pc-1"`, to the command names. It runs when the
terminal starts and after every command, so a command can store something in
`Session.Values` and have it suggested from then on.

## Examples

```sh
go run ./examples/basic   # in this terminal
go run ./examples/ssh     # then: ssh -p 23234 localhost
```

## License

[MIT](LICENSE)
