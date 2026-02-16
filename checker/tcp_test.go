package checker

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestTCPChecker_Success(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to create listener: %v", err)
	}
	defer listener.Close()

	checker := NewTCPChecker(listener.Addr().String(), 10*time.Second)
	result := checker.Check(context.Background())

	if !result.Success {
		t.Errorf("expected success, got error: %s", result.Error)
	}
}

func TestTCPChecker_Failure(t *testing.T) {
	checker := NewTCPChecker("127.0.0.1:9", 100*time.Millisecond)
	result := checker.Check(context.Background())

	if result.Success {
		t.Error("expected failure for unreachable port")
	}
}

func TestTCPChecker_Timeout(t *testing.T) {
	checker := NewTCPChecker("192.0.2.1:80", 50*time.Millisecond)
	result := checker.Check(context.Background())

	if result.Success {
		t.Error("expected failure due to timeout")
	}
}
