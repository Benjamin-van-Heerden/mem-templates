package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"app/internal/auth"
	"app/internal/config"
	"app/internal/db"
	"app/internal/server"
)

func serve(ctx context.Context, environ []string, stdout io.Writer) error {
	cfg, err := config.Load(environ)
	if err != nil {
		return err
	}
	log := newLogger(cfg.Env == config.Development, stdout)

	if err := migrateWith(ctx, cfg, log); err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL.Value())
	if err != nil {
		return err
	}
	defer pool.Close()

	authService := auth.NewService(pool, cfg.SecureCookies())
	if err := authService.SyncSuperAdmin(ctx, auth.SuperAdminAccount{Email: cfg.SuperAdmin.Email, Name: cfg.SuperAdmin.Name, Password: cfg.SuperAdmin.Password.Value()}, log); err != nil {
		return fmt.Errorf("sync the super admin: %w", err)
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(server.Deps{Config: cfg, Log: log, Pool: pool, Auth: authService, Version: version}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	var wg sync.WaitGroup
	jobs, stopJobs := context.WithCancel(ctx)
	defer stopJobs()
	wg.Go(func() { every(jobs, time.Hour, "delete expired sessions", log, authService.DeleteExpiredSessions) })

	errs := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "url", cfg.URL, "version", version)
		errs <- srv.ListenAndServe()
	}()
	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	stopJobs()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdown)
	wg.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
