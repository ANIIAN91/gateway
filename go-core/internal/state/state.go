package state

import "fmt"

const (
	Scheduled       = "scheduled"
	Active          = "active"
	AutoRunning     = "auto_running"
	AutoDone        = "auto_done"
	UserDone        = "user_done"
	WaitingConfirm  = "waiting_confirm"
	WaitingEvidence = "waiting_evidence"
	Stale           = "stale"
	Risk            = "risk"
	Overdue         = "overdue"
	Failed          = "failed"
	Snoozed         = "snoozed"
	Cancelled       = "cancelled"
)

var allowed = map[string]map[string]bool{
	Scheduled:       {Active: true, AutoRunning: true, WaitingConfirm: true, WaitingEvidence: true, Cancelled: true},
	Active:          {WaitingConfirm: true, WaitingEvidence: true, UserDone: true, Stale: true, Risk: true, Snoozed: true, Cancelled: true},
	AutoRunning:     {AutoDone: true, Failed: true, Risk: true},
	Failed:          {AutoRunning: true, Risk: true, Snoozed: true, Cancelled: true},
	WaitingConfirm:  {UserDone: true, Risk: true, Overdue: true, Snoozed: true, Cancelled: true},
	WaitingEvidence: {AutoDone: true, Risk: true, Stale: true, Snoozed: true, Cancelled: true},
	Risk:            {UserDone: true, AutoDone: true, Overdue: true, Snoozed: true, Cancelled: true, WaitingConfirm: true, WaitingEvidence: true},
	Overdue:         {UserDone: true, Snoozed: true, Cancelled: true},
	Stale:           {Active: true, WaitingEvidence: true, UserDone: true, Snoozed: true, Cancelled: true},
	Snoozed:         {Active: true, WaitingConfirm: true, WaitingEvidence: true, Risk: true, Overdue: true, Cancelled: true, UserDone: true},
	AutoDone:        {},
	UserDone:        {},
	Cancelled:       {},
}

func CanTransition(current, next string) bool {
	if current == next {
		return true
	}
	return allowed[current][next]
}

func AssertTransition(current, next string) error {
	if CanTransition(current, next) {
		return nil
	}
	return fmt.Errorf("invalid task status transition: %s -> %s", current, next)
}
