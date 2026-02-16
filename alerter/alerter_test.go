package alerter

import (
	"testing"
	"time"
	"upman/checker"
)

func TestAlerter_StateTransitions(t *testing.T) {
	alerter := New(nil, nil)

	successResult := checker.Result{Success: true, Timestamp: time.Now()}
	failureResult := checker.Result{Success: false, Error: "test error", Timestamp: time.Now()}

	if alerter.GetState("test") != StateOK {
		t.Error("initial state should be OK")
	}

	alerter.Evaluate("test", "http://example.com", failureResult, 2)
	if alerter.GetState("test") != StateDegraded {
		t.Error("state should be DEGRADED after first failure")
	}

	alerter.Evaluate("test", "http://example.com", failureResult, 2)
	if alerter.GetState("test") != StateDown {
		t.Error("state should be DOWN after threshold failures")
	}

	alerter.Evaluate("test", "http://example.com", successResult, 2)
	if alerter.GetState("test") != StateOK {
		t.Error("state should be OK after recovery")
	}
}

func TestAlerter_RecoveryFromDegraded(t *testing.T) {
	alerter := New(nil, nil)

	failureResult := checker.Result{Success: false, Error: "test error", Timestamp: time.Now()}
	successResult := checker.Result{Success: true, Timestamp: time.Now()}

	alerter.Evaluate("test", "http://example.com", failureResult, 2)
	if alerter.GetState("test") != StateDegraded {
		t.Error("state should be DEGRADED")
	}

	alerter.Evaluate("test", "http://example.com", successResult, 2)
	if alerter.GetState("test") != StateOK {
		t.Error("state should recover to OK without sending alert")
	}
}
