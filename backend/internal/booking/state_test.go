package booking

import (
	"testing"

	"sportbook/internal/domain"
)

func TestTransitions(t *testing.T) {
	s, err := StateOf(domain.StatusPending).Confirm()
	if err != nil || s.Status() != domain.StatusConfirmed {
		t.Fatalf("pending->confirmed failed: %v", err)
	}
	if _, err := StateOf(domain.StatusCancelled).Confirm(); err == nil {
		t.Fatal("cancelled must not be confirmed")
	}
	if _, err := StateOf(domain.StatusCompleted).Cancel(); err == nil {
		t.Fatal("completed must not be cancelled")
	}
	if s, _ := StateOf(domain.StatusConfirmed).Complete(); s.Status() != domain.StatusCompleted {
		t.Fatal("confirmed->completed failed")
	}
}
