package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	"upman/alerter"
	"upman/config"
	"upman/scheduler"
	"upman/server"
	"upman/store"
)

func Run(configPath string, logger *slog.Logger, version string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logger.Info("loaded configuration", "checks", len(cfg.Checks), "alerts", len(cfg.Alerts))

	st, err := store.NewSQLite(cfg.Storage.Path)
	if err != nil {
		return fmt.Errorf("failed to initialize store: %w", err)
	}
	defer st.Close()

	logger.Info("initialized database", "path", cfg.Storage.Path)

	channels := createAlertChannels(cfg.Alerts)
	alrt := alerter.New(channels, st)

	sched := scheduler.New(cfg.Checks, cfg.Alerts, st, alrt, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched.Start(ctx)

	srv := server.New(cfg.Server, st, cfg.Checks, version, logger)

	go func() {
		if err := srv.Start(); err != nil {
			logger.Error("server error", "error", err)
			cancel()
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	logger.Info("received shutdown signal")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("error during server shutdown", "error", err)
	}

	cancel()
	sched.Stop()

	logger.Info("shutdown complete")
	return nil
}

func createAlertChannels(alerts []config.Alert) []alerter.AlertChannel {
	var channels []alerter.AlertChannel

	for _, alert := range alerts {
		switch alert.Type {
		case "webhook":
			ch := alerter.NewWebhookChannel(alert.URL, alert.Method, alert.Headers, alert.Template)
			channels = append(channels, ch)
		case "email":
			ch := alerter.NewEmailChannel(alert.SMTPHost, alert.SMTPPort, alert.Username, alert.Password, alert.From, alert.To)
			channels = append(channels, ch)
		}
	}

	return channels
}
