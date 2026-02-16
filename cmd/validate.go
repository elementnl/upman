package cmd

import (
	"fmt"
	"log/slog"
	"upman/config"
)

func Validate(configPath string, logger *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	logger.Info("configuration is valid",
		"checks", len(cfg.Checks),
		"alerts", len(cfg.Alerts),
	)

	fmt.Println("✓ Configuration is valid")
	fmt.Printf("  Checks: %d\n", len(cfg.Checks))
	fmt.Printf("  Alerts: %d\n", len(cfg.Alerts))

	return nil
}
