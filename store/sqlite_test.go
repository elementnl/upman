package store

import (
	"os"
	"testing"
	"time"
	"upman/checker"
)

func TestSQLiteStore_SaveAndGetResult(t *testing.T) {
	tmpFile := "test_upman.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer store.Close()

	result := checker.Result{
		Success:   true,
		Latency:   100 * time.Millisecond,
		Status:    200,
		Timestamp: time.Now(),
	}

	err = store.SaveResult("test-check", result)
	if err != nil {
		t.Fatalf("failed to save result: %v", err)
	}

	latest, err := store.GetLatestResult("test-check")
	if err != nil {
		t.Fatalf("failed to get latest result: %v", err)
	}

	if latest == nil {
		t.Fatal("expected result, got nil")
	}

	if !latest.Success {
		t.Error("expected success=true")
	}

	if latest.Status != 200 {
		t.Errorf("expected status 200, got %d", latest.Status)
	}
}

func TestSQLiteStore_GetUptimePercent(t *testing.T) {
	tmpFile := "test_upman2.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer store.Close()

	now := time.Now()
	for i := 0; i < 10; i++ {
		result := checker.Result{
			Success:   i < 9,
			Latency:   100 * time.Millisecond,
			Timestamp: now.Add(time.Duration(i) * time.Minute),
		}
		if err := store.SaveResult("test-check", result); err != nil {
			t.Fatalf("failed to save result: %v", err)
		}
	}

	uptime, err := store.GetUptimePercent("test-check", now.Add(-1*time.Hour))
	if err != nil {
		t.Fatalf("failed to get uptime: %v", err)
	}

	expected := 90.0
	if uptime != expected {
		t.Errorf("expected uptime %f%%, got %f%%", expected, uptime)
	}
}

func TestSQLiteStore_Cleanup(t *testing.T) {
	tmpFile := "test_upman3.db"
	defer os.Remove(tmpFile)

	store, err := NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer store.Close()

	oldResult := checker.Result{
		Success:   true,
		Latency:   100 * time.Millisecond,
		Timestamp: time.Now().Add(-48 * time.Hour),
	}

	newResult := checker.Result{
		Success:   true,
		Latency:   100 * time.Millisecond,
		Timestamp: time.Now(),
	}

	store.SaveResult("test-check", oldResult)
	store.SaveResult("test-check", newResult)

	err = store.Cleanup(24 * time.Hour)
	if err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}

	history, err := store.GetHistory("test-check", time.Now().Add(-72*time.Hour), 100)
	if err != nil {
		t.Fatalf("failed to get history: %v", err)
	}

	if len(history) != 1 {
		t.Errorf("expected 1 result after cleanup, got %d", len(history))
	}
}
