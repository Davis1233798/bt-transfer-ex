package core

import "testing"

func TestJob_CanTransition(t *testing.T) {
	if !CanTransition(Queued, Running) || !CanTransition(Running, Completed) || CanTransition(Completed, Running) {
		t.Fatal("invalid job transition rule")
	}
}
