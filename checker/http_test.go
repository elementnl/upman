package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPChecker_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	checker, err := NewHTTPChecker(server.URL, "GET", nil, "", 10*time.Second, 0, "", "")
	if err != nil {
		t.Fatalf("failed to create checker: %v", err)
	}

	result := checker.Check(context.Background())
	if !result.Success {
		t.Errorf("expected success, got error: %s", result.Error)
	}
	if result.Status != 200 {
		t.Errorf("expected status 200, got %d", result.Status)
	}
}

func TestHTTPChecker_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	checker, err := NewHTTPChecker(server.URL, "GET", nil, "", 50*time.Millisecond, 0, "", "")
	if err != nil {
		t.Fatalf("failed to create checker: %v", err)
	}

	result := checker.Check(context.Background())
	if result.Success {
		t.Error("expected failure due to timeout")
	}
}

func TestHTTPChecker_BadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	checker, err := NewHTTPChecker(server.URL, "GET", nil, "", 10*time.Second, 0, "", "")
	if err != nil {
		t.Fatalf("failed to create checker: %v", err)
	}

	result := checker.Check(context.Background())
	if result.Success {
		t.Error("expected failure due to 500 status")
	}
}

func TestHTTPChecker_BodyContains(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello World"))
	}))
	defer server.Close()

	checker, err := NewHTTPChecker(server.URL, "GET", nil, "", 10*time.Second, 0, "World", "")
	if err != nil {
		t.Fatalf("failed to create checker: %v", err)
	}

	result := checker.Check(context.Background())
	if !result.Success {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	checker2, err := NewHTTPChecker(server.URL, "GET", nil, "", 10*time.Second, 0, "Missing", "")
	if err != nil {
		t.Fatalf("failed to create checker: %v", err)
	}

	result2 := checker2.Check(context.Background())
	if result2.Success {
		t.Error("expected failure due to missing body content")
	}
}
