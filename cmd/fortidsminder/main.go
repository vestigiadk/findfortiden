// Kommandoen fortidsminder importerer data og kører webserveren.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vestigiadk/fortidsminder/internal/store"
	"github.com/vestigiadk/fortidsminder/internal/web"
	"github.com/vestigiadk/fortidsminder/internal/wfs"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		slog.Error("afsluttet med fejl", "fejl", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("miljøvariablen DATABASE_URL mangler")
	}
	db, err := store.Open(ctx, dsn)
	if err != nil {
		return fmt.Errorf("ugyldig DATABASE_URL: %w", err)
	}
	defer db.Close()

	switch cmd {
	case "serve":
		return serve(ctx, db)
	case "import":
		fs := flag.NewFlagSet("import", flag.ContinueOnError)
		source := fs.String("url", wfs.DefaultURL, "WFS-tjenestens adresse")
		minCount := fs.Int("min", 30000, "afvis importen, hvis den har færre poster")
		if err := fs.Parse(args); err != nil {
			return err
		}
		return importAll(ctx, db, *source, *minCount)
	default:
		return fmt.Errorf("ukendt kommando %q (brug serve eller import)", cmd)
	}
}

func importAll(ctx context.Context, db *store.Store, source string, minCount int) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	if err := db.Migrate(ctx); err != nil {
		return err
	}
	ms, err := wfs.Client{URL: source, HTTP: &http.Client{Timeout: 2 * time.Minute}}.Fetch(ctx)
	if err != nil {
		return err
	}
	if err := db.Replace(ctx, ms, minCount); err != nil {
		return err
	}
	slog.Info("import færdig", "antal", len(ms))
	return nil
}

func serve(ctx context.Context, db *store.Store) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	handler, err := web.New(db)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr: net.JoinHostPort(os.Getenv("HOST"), port), Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("lytter", "adresse", srv.Addr)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
