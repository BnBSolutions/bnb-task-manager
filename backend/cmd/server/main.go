// Command server runs the BNB Innovate task manager.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/api"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/config"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/db"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/web"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	st := store.New(pool)
	if err := bootstrapAdmin(ctx, st, cfg, log); err != nil {
		return err
	}

	notifier := telegram.NewNotifier(cfg.TelegramBotToken, st, log, cfg.Location, cfg.PublicURL, cfg.MorningSummaryHour)
	go notifier.Run(ctx)
	go purgeSessions(ctx, st, log)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.New(cfg, st, notifier, log, web.Static()).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       5 * time.Minute, // large uploads
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr, "public_url", cfg.PublicURL, "telegram", notifier.Enabled())
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// bootstrapAdmin creates the first admin from ADMIN_EMAIL / ADMIN_PASSWORD
// when the database has no users yet.
func bootstrapAdmin(ctx context.Context, st *store.Store, cfg config.Config, log *slog.Logger) error {
	n, err := st.CountUsers(ctx)
	if err != nil || n > 0 {
		return err
	}
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		log.Warn("no users yet: set ADMIN_EMAIL and ADMIN_PASSWORD to create the first admin")
		return nil
	}
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return errors.New("ADMIN_PASSWORD must have at least 8 characters")
	}
	_, err = st.CreateUser(ctx, store.NewUser{
		Name: cfg.AdminName, Email: strings.TrimSpace(cfg.AdminEmail), PasswordHash: hash, IsDeveloper: true, Lang: "ro",
	})
	if err == nil {
		log.Info("created first admin", "email", cfg.AdminEmail)
	}
	return err
}

func purgeSessions(ctx context.Context, st *store.Store, log *slog.Logger) {
	t := time.NewTicker(6 * time.Hour)
	defer t.Stop()
	for {
		if err := st.PurgeExpiredSessions(ctx); err != nil && ctx.Err() == nil {
			log.Warn("purge sessions", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
