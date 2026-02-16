package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"upman/alerter"
	"upman/checker"
	"upman/config"
	"upman/store"
)

type Scheduler struct {
	checks         []config.Check
	alertThreshold int
	store          store.Store
	alerter        *alerter.Alerter
	logger         *slog.Logger
	wg             sync.WaitGroup
	stop           chan struct{}
}

func New(checks []config.Check, alerts []config.Alert, st store.Store, alrt *alerter.Alerter, logger *slog.Logger) *Scheduler {
	threshold := 1
	for _, a := range alerts {
		if a.After > threshold {
			threshold = a.After
		}
	}

	return &Scheduler{
		checks:         checks,
		alertThreshold: threshold,
		store:          st,
		alerter:        alrt,
		logger:         logger,
		stop:           make(chan struct{}),
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	s.logger.Info("starting scheduler", "checks", len(s.checks))

	for _, check := range s.checks {
		s.wg.Add(1)
		go s.runCheck(ctx, check)
	}

	s.wg.Add(1)
	go s.cleanupWorker(ctx)
}

func (s *Scheduler) Stop() {
	s.logger.Info("stopping scheduler")
	close(s.stop)
	s.wg.Wait()
	s.logger.Info("scheduler stopped")
}

func (s *Scheduler) runCheck(ctx context.Context, check config.Check) {
	defer s.wg.Done()

	chk, err := s.createChecker(check)
	if err != nil {
		s.logger.Error("failed to create checker", "check", check.Name, "error", err)
		return
	}

	ticker := time.NewTicker(check.Interval)
	defer ticker.Stop()

	s.executeCheck(ctx, check, chk)

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stop:
			return
		case <-ticker.C:
			s.executeCheck(ctx, check, chk)
		}
	}
}

func (s *Scheduler) executeCheck(ctx context.Context, check config.Check, chk checker.Checker) {
	checkCtx, cancel := context.WithTimeout(ctx, check.Timeout)
	defer cancel()

	result := chk.Check(checkCtx)

	if err := s.store.SaveResult(check.Name, result); err != nil {
		s.logger.Error("failed to save result", "check", check.Name, "error", err)
	}

	url := check.URL
	if url == "" {
		url = check.Host
	}

	s.alerter.Evaluate(check.Name, url, result, s.alertThreshold)

	status := "success"
	if !result.Success {
		status = "failure"
	}
	s.logger.Debug("check completed",
		"check", check.Name,
		"status", status,
		"latency", result.Latency,
		"error", result.Error,
	)
}

func (s *Scheduler) createChecker(check config.Check) (checker.Checker, error) {
	if check.Type == "http" {
		return checker.NewHTTPChecker(
			check.URL,
			check.Method,
			check.Headers,
			check.Body,
			check.Timeout,
			check.Expect.Status,
			check.Expect.BodyContains,
			check.Expect.BodyMatches,
		)
	}

	if check.Type == "tcp" {
		return checker.NewTCPChecker(check.Host, check.Timeout), nil
	}

	return nil, fmt.Errorf("unknown check type: %s", check.Type)
}

func (s *Scheduler) cleanupWorker(ctx context.Context) {
	defer s.wg.Done()

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stop:
			return
		case <-ticker.C:
			s.logger.Info("running database cleanup")
			if err := s.store.Cleanup(30 * 24 * time.Hour); err != nil {
				s.logger.Error("cleanup failed", "error", err)
			}
		}
	}
}
