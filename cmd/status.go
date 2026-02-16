package cmd

import (
	"fmt"
	"log/slog"
	"upman/config"
	"upman/store"
)

func Status(configPath string, logger *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	st, err := store.NewSQLite(cfg.Storage.Path)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer st.Close()

	results, err := st.GetAllLatest()
	if err != nil {
		return fmt.Errorf("failed to fetch status: %w", err)
	}

	fmt.Println("Current Status:")
	fmt.Println()

	up, down := 0, 0

	for _, check := range cfg.Checks {
		result := results[check.Name]

		status := "unknown"
		latency := "-"

		if result != nil {
			if result.Success {
				status = "up"
				up++
			} else {
				status = "down"
				down++
			}
			latency = fmt.Sprintf("%dms", result.Latency.Milliseconds())
		}

		emoji := "⚪"
		if status == "up" {
			emoji = "🟢"
		} else if status == "down" {
			emoji = "🔴"
		}

		fmt.Printf("%s %-30s %s (%s)\n", emoji, check.Name, status, latency)
	}

	fmt.Println()
	fmt.Printf("Total: %d | Up: %d | Down: %d\n", len(cfg.Checks), up, down)

	return nil
}
