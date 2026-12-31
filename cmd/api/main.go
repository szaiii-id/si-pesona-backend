package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata"

	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("gagal memuat config", "error", err)
		os.Exit(1)
	}
	slog.Info("config loaded", "port", cfg.Port, "env", cfg.AppEnv, "access_ttl", cfg.AccessTokenTTL.String())

	dbPool := config.ConnectDB(cfg.DatabaseURL)
	defer dbPool.Close()

	hariLiburRepo := repository.NewHariLiburRepository(dbPool)
	hariLiburService := service.NewHariLiburService(hariLiburRepo, cfg.HolidaySyncURL, cfg.HolidaySyncTimeout)
	router := handler.SetupRouter(dbPool, cfg, hariLiburService)

	bgCtx, cancelBg := context.WithCancel(context.Background())
	defer cancelBg()
	service.StartHolidayScheduler(bgCtx, hariLiburService, cfg.HolidaySyncURL != "", cfg.HolidaySyncInterval)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		slog.Info("SI-PESONA API server started", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	cancelBg()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown gagal", "error", err)
	}
	slog.Info("server stopped")
}
