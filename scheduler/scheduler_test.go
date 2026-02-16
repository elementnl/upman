package scheduler

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"
	"upman/alerter"
	"upman/config"
	"upman/store"
)

func TestScheduler_StartStop(t *testing.T) {
	tmpFile := "test_scheduler.db"
	defer os.Remove(tmpFile)

	st, err := store.NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer st.Close()

	alrt := alerter.New(nil, st)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	checks := []config.Check{
		{
			Name:     "test-check",
			Type:     "http",
			URL:      "http://example.com",
			Method:   "GET",
			Interval: 1 * time.Second,
			Timeout:  5 * time.Second,
		},
	}

	alerts := []config.Alert{{Type: "webhook", After: 1}}
	scheduler := New(checks, alerts, st, alrt, logger)

	ctx, cancel := context.WithCancel(context.Background())
	scheduler.Start(ctx)

	time.Sleep(2 * time.Second)

	cancel()
	scheduler.Stop()

	result, err := st.GetLatestResult("test-check")
	if err != nil {
		t.Fatalf("failed to get result: %v", err)
	}

	if result == nil {
		t.Error("expected at least one check result")
	}
}
