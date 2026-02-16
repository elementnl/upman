package alerter

import (
	"context"
	"sync"
	"time"
	"upman/checker"
	"upman/store"
)

type AlertType string

const (
	AlertDown     AlertType = "down"
	AlertRecovery AlertType = "recovery"
)

type CheckState string

const (
	StateOK       CheckState = "ok"
	StateDegraded CheckState = "degraded"
	StateDown     CheckState = "down"
)

type Alert struct {
	Type      AlertType
	CheckName string
	URL       string
	Error     string
	Timestamp time.Time
	Downtime  time.Duration
}

type AlertChannel interface {
	Send(ctx context.Context, alert Alert) error
}

type Alerter struct {
	channels []AlertChannel
	states   map[string]*checkState
	store    store.Store
	mu       sync.RWMutex
}

type checkState struct {
	state         CheckState
	failureCount  int
	threshold     int
	downSince     time.Time
	lastAlertTime time.Time
}

func New(channels []AlertChannel, st store.Store) *Alerter {
	return &Alerter{
		channels: channels,
		states:   make(map[string]*checkState),
		store:    st,
	}
}

func (a *Alerter) Evaluate(checkName string, url string, result checker.Result, threshold int) {
	a.mu.Lock()
	defer a.mu.Unlock()

	state, exists := a.states[checkName]
	if !exists {
		state = &checkState{
			state:     StateOK,
			threshold: threshold,
		}
		a.states[checkName] = state
	}

	if threshold > 0 && state.threshold != threshold {
		state.threshold = threshold
	}

	now := time.Now()
	minAlertInterval := time.Minute

	if result.Success {
		if state.state == StateDown {
			downtime := now.Sub(state.downSince)
			alert := Alert{
				Type:      AlertRecovery,
				CheckName: checkName,
				URL:       url,
				Timestamp: now,
				Downtime:  downtime,
			}

			if now.Sub(state.lastAlertTime) >= minAlertInterval {
				a.sendAlert(alert)
				state.lastAlertTime = now
			}

			if a.store != nil {
				a.store.SaveAlert(checkName, string(AlertRecovery), "", int(downtime.Seconds()))
			}
		}

		state.state = StateOK
		state.failureCount = 0
		state.downSince = time.Time{}
	} else {
		state.failureCount++

		if state.state == StateOK {
			state.state = StateDegraded
		}

		if state.state == StateDegraded && state.failureCount >= state.threshold {
			state.state = StateDown
			state.downSince = now

			alert := Alert{
				Type:      AlertDown,
				CheckName: checkName,
				URL:       url,
				Error:     result.Error,
				Timestamp: now,
			}

			if now.Sub(state.lastAlertTime) >= minAlertInterval {
				a.sendAlert(alert)
				state.lastAlertTime = now
			}

			if a.store != nil {
				a.store.SaveAlert(checkName, string(AlertDown), result.Error, 0)
			}
		}
	}
}

func (a *Alerter) sendAlert(alert Alert) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, channel := range a.channels {
		go func(ch AlertChannel) {
			ch.Send(ctx, alert)
		}(channel)
	}
}

func (a *Alerter) GetState(checkName string) CheckState {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if state, exists := a.states[checkName]; exists {
		return state.state
	}
	return StateOK
}
