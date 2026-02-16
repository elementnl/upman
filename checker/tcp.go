package checker

import (
	"context"
	"fmt"
	"net"
	"time"
)

type TCPChecker struct {
	Host    string
	Timeout time.Duration
}

func NewTCPChecker(host string, timeout time.Duration) *TCPChecker {
	return &TCPChecker{
		Host:    host,
		Timeout: timeout,
	}
}

func (t *TCPChecker) Check(ctx context.Context) Result {
	start := time.Now()
	result := Result{
		Timestamp: start,
		Status:    0,
	}

	dialer := net.Dialer{
		Timeout: t.Timeout,
	}

	conn, err := dialer.DialContext(ctx, "tcp", t.Host)
	if err != nil {
		result.Error = fmt.Sprintf("connection failed: %v", err)
		result.Latency = time.Since(start)
		return result
	}
	defer conn.Close()

	result.Latency = time.Since(start)
	result.Success = true
	return result
}
