package scanner

import (
	"context"
	"os"
	"testing"
)

func TestTerminateRejectsInvalidPID(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if err := Terminate(context.Background(), pid, false); err == nil {
			t.Errorf("expected error for pid %d", pid)
		}
	}
}

func TestTerminateRefusesOwnProcess(t *testing.T) {
	for _, force := range []bool{false, true} {
		if err := Terminate(context.Background(), os.Getpid(), force); err == nil {
			t.Errorf("expected error when signalling own process (force=%v)", force)
		}
	}
}
