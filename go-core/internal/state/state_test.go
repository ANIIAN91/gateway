package state

import "testing"

func TestTransitions(t *testing.T) {
	if !CanTransition(WaitingConfirm, Overdue) {
		t.Fatalf("waiting_confirm should transition to overdue")
	}
	if CanTransition(UserDone, Active) {
		t.Fatalf("user_done should be terminal")
	}
	if err := AssertTransition(Scheduled, UserDone); err == nil {
		t.Fatalf("expected invalid transition error")
	}
}
