package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"upman/checker"
	"upman/config"
)

func Check(configPath string, checkName string, logger *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	var targetCheck *config.Check
	for i := range cfg.Checks {
		if cfg.Checks[i].Name == checkName {
			targetCheck = &cfg.Checks[i]
			break
		}
	}

	if targetCheck == nil {
		return fmt.Errorf("check '%s' not found in configuration", checkName)
	}

	fmt.Printf("Running check: %s\n", targetCheck.Name)

	var chk checker.Checker
	if targetCheck.Type == "http" {
		chk, err = checker.NewHTTPChecker(
			targetCheck.URL,
			targetCheck.Method,
			targetCheck.Headers,
			targetCheck.Body,
			targetCheck.Timeout,
			targetCheck.Expect.Status,
			targetCheck.Expect.BodyContains,
			targetCheck.Expect.BodyMatches,
		)
		if err != nil {
			return fmt.Errorf("failed to create checker: %w", err)
		}
	} else if targetCheck.Type == "tcp" {
		chk = checker.NewTCPChecker(targetCheck.Host, targetCheck.Timeout)
	} else {
		return fmt.Errorf("unsupported check type: %s", targetCheck.Type)
	}

	ctx, cancel := context.WithTimeout(context.Background(), targetCheck.Timeout)
	defer cancel()

	result := chk.Check(ctx)

	fmt.Println()
	if result.Success {
		fmt.Println("✓ Check passed")
	} else {
		fmt.Println("✗ Check failed")
	}
	fmt.Printf("  Latency: %dms\n", result.Latency.Milliseconds())
	if result.Status > 0 {
		fmt.Printf("  Status: %d\n", result.Status)
	}
	if result.Error != "" {
		fmt.Printf("  Error: %s\n", result.Error)
	}
	fmt.Printf("  Timestamp: %s\n", result.Timestamp.Format(time.RFC3339))

	if !result.Success {
		return fmt.Errorf("check failed")
	}

	return nil
}
