package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
	"upman/checker"
	"upman/config"
	"upman/store"
)

func TestHandler_Health(t *testing.T) {
	handler := NewHandler(nil, []config.Check{}, "1.0.0")

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler.handleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestHandler_Status(t *testing.T) {
	tmpFile := "test_server.db"
	defer os.Remove(tmpFile)

	st, err := store.NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer st.Close()

	checks := []config.Check{
		{Name: "test-check", URL: "http://example.com"},
	}

	result := checker.Result{
		Success:   true,
		Latency:   100 * time.Millisecond,
		Timestamp: time.Now(),
	}
	st.SaveResult("test-check", result)

	handler := NewHandler(st, checks, "1.0.0")

	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()

	handler.handleStatus(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestHandler_CheckDetail(t *testing.T) {
	tmpFile := "test_server2.db"
	defer os.Remove(tmpFile)

	st, err := store.NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer st.Close()

	checks := []config.Check{
		{Name: "test-check", URL: "http://example.com"},
	}

	result := checker.Result{
		Success:   true,
		Latency:   100 * time.Millisecond,
		Timestamp: time.Now(),
	}
	st.SaveResult("test-check", result)

	handler := NewHandler(st, checks, "1.0.0")

	req := httptest.NewRequest("GET", "/api/checks/test-check", nil)
	req.SetPathValue("name", "test-check")
	w := httptest.NewRecorder()

	handler.handleCheckDetail(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestHandler_CheckDetail_NotFound(t *testing.T) {
	tmpFile := "test_server3.db"
	defer os.Remove(tmpFile)

	st, err := store.NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer st.Close()

	handler := NewHandler(st, []config.Check{}, "1.0.0")

	req := httptest.NewRequest("GET", "/api/checks/nonexistent", nil)
	req.SetPathValue("name", "nonexistent")
	w := httptest.NewRecorder()

	handler.handleCheckDetail(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}
