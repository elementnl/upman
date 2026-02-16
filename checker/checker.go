package checker

import (
	"context"
	"time"
)

type Result struct {
	Success   bool
	Latency   time.Duration
	Status    int
	Error     string
	Body      string
	Timestamp time.Time
}

type Checker interface {
	Check(ctx context.Context) Result
}
