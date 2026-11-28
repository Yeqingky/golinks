package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	golinks "github.com/Yeqingky/golinks"
	"github.com/Yeqingky/golinks/internal/auth"
	"github.com/Yeqingky/golinks/internal/cache"
	"github.com/Yeqingky/golinks/internal/clicklog"
	"github.com/Yeqingky/golinks/internal/config"
	"github.com/Yeqingky/golinks/internal/database"
	"github.com/Yeqingky/golinks/internal/geoip"
	"github.com/Yeqingky/golinks/internal/orphanlog"
	"github.com/Yeqingky/golinks/internal/server"
	"github.com/Yeqingky/golinks/internal/store"
	"github.com/Yeqingky/golinks/internal/warm"
)

func main() {
	if err := run(); err != nil {
		slog.Error("golinks stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	migrateCtx, cancelMigrate := context.WithTimeout(ctx, 60*time.Second)
	err = database.Migrate(migrateCtx, pool)
	cancelMigrate()
	if err != nil {
		return err
	}

	st := store.New(pool)
	settings, err := st.GetSettings(ctx)
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}

	redirectCache := cache.New(cache.Options{
		Enabled:  cfg.RedisEnabled,
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}, logger)
	defer redirectCache.Close()

	geoService := geoip.New(logger)
	backfiller := geoip.NewBackfiller(st, geoService, logger)
	updater := geoip.NewUpdater(cfg.GeoIPDir, geoService, logger, func() {
		backfiller.Trigger()
	})

	clicks := clicklog.New(st, redirectCache, geoService, logger)
	defer clicks.Close()

	orphans := orphanlog.New(st, logger)
	defer orphans.Close()

	authService := auth.New(st)
	webFS, err := fs.Sub(golinks.WebDist, "web/dist")
	if err != nil {
		return fmt.Errorf("open embedded frontend: %w", err)
	}

	setupRequired, err := authService.SetupRequired(ctx)
	if err != nil {
		return fmt.Errorf("check administrator setup: %w", err)
	}
	if setupRequired {
		logger.Info("administrator account is not initialized; complete setup in the web UI")
	}

	router, err := server.NewRouter(server.Deps{
		Store:    st,
		Cache:    redirectCache,
		Clicks:   clicks,
		Orphans:  orphans,
		Auth:     authService,
		Logger:   logger,
		WebFS:    webFS,
		Timezone: cfg.Timezone,
		Settings: settings,
		Geo:      geoService,
	})
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(cfg.ListenHost, strconv.Itoa(cfg.Port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	httpServer := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Minute,
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	warmer := &warm.Warmer{Store: st, Cache: redirectCache, Logger: logger}
	go warmer.Run(ctx)
	go backfiller.Run(ctx)
	go orphanlog.RunCleaner(ctx, st, logger)
	updaterDone := make(chan struct{})
	go func() {
		defer close(updaterDone)
		updater.Run(ctx)
	}()
	defer func() {
		stop()
		select {
		case <-updaterDone:
		case <-time.After(5 * time.Second):
			logger.Warn("geoip updater did not stop within 5 seconds")
		}
	}()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- httpServer.Serve(listener)
	}()
	logger.Info("golinks listening",
		"addr", addr,
		"timezone", cfg.Timezone.String(),
		"redis_enabled", cfg.RedisEnabled,
		"geoip_dir", cfg.GeoIPDir,
	)

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}
	return nil
}
