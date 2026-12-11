// Command ssh serves a bobashell terminal over SSH. Each connection gets its
// own terminal. Try: ssh -p 23234 localhost
package main

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
	"github.com/beritani/bobashell"
	"github.com/beritani/bobashell/examples/commands"
)

const (
	host = "localhost"
	port = "23234"
)

func main() {
	sh := bobashell.New(
		bobashell.WithHost("bobashell"),
		bobashell.WithWelcome("Welcome to bobashell over SSH! Type \"help\" to see the commands.\n"),
	)
	sh.AddCommand(commands.All()...)

	handler := func(s ssh.Session) *tea.Program {
		if _, _, active := s.Pty(); !active {
			wish.Fatalln(s, "no active terminal, skipping")
			return nil
		}
		m := sh.Model(bobashell.WithUser(s.User()))
		return tea.NewProgram(m, bubbletea.MakeOptions(s)...)
	}

	srv, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		// Generated on first run if it does not exist.
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.MiddlewareWithProgramHandler(handler),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatal("could not create server", "error", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)
	log.Info("starting SSH server", "host", host, "port", port)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("could not start server", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Info("stopping SSH server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("could not stop server", "error", err)
	}
}
