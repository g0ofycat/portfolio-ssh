package main

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	teawish "charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
	"charm.land/wish/v2/ratelimiter"
	"golang.org/x/time/rate"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	host := env("HOST", "0.0.0.0")
	port := env("PORT", "2222")
	hostKey := env("HOST_KEY_PATH", "./host_key")

	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(hostKey),
		wish.WithVersion("SSH-2.0-portfolio-ssh"),
		wish.WithIdleTimeout(2*time.Minute),
		wish.WithMaxTimeout(15*time.Minute),
		wish.WithMiddleware(
			teawish.Middleware(teaHandler),
			activeterm.Middleware(),
			logging.StructuredMiddleware(),
			// Middlewares run last-to-first, so this is the first check a
			// session hits. Every visitor arrives from the Serveo tunnel as
			// 127.0.0.1, so this is a shared budget rather than a per-visitor
			// limit; keep it generous enough for normal browsing.
			ratelimiter.Middleware(ratelimiter.NewRateLimiter(rate.Limit(5), 20, 16)),
		),
	)
	if err != nil {
		log.Error("create server", "error", err)
		os.Exit(1)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	addr := net.JoinHostPort(host, port)
	log.Info("portfolio-ssh listening", "address", addr, "hostKey", hostKey)

	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("serve", "error", err)
			done <- nil
		}
	}()

	<-done

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("shutdown", "error", err)
	}
}

func teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, ok := sess.Pty()
	if !ok {
		return nil, nil
	}
	return newModel(pty.Window.Width, pty.Window.Height, sanitizeUser(sess.User())), nil
}

// sanitizeUser strips control characters so a client-supplied SSH username
// cannot inject escape sequences into the rendered TUI, and caps its length.
func sanitizeUser(user string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r > 0x7e {
			return -1
		}
		return r
	}, user)
	if len(clean) > 64 {
		clean = clean[:64]
	}
	if clean == "" {
		return "visitor"
	}
	return clean
}
