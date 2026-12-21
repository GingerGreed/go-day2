package safeexecutor

import (
	"errors"
	"strings"
	"testing"
)

func TestExecuteSafely(t *testing.T) {
	calls := 0
	if err := ExecuteSafely(func() { calls++ }); err != nil {
		t.Fatalf("ExecuteSafely() returned unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("function called %d times, want 1", calls)
	}
}

func TestExecuteSafelyConvertsStringPanic(t *testing.T) {
	err := ExecuteSafely(func() { panic("boom") })
	if err == nil || err.Error() != "panic recovered: boom" {
		t.Fatalf("ExecuteSafely() error = %v, want panic recovered: boom", err)
	}
}

func TestExecuteSafelyWrapsErrorPanic(t *testing.T) {
	rootErr := errors.New("root cause")
	err := ExecuteSafely(func() { panic(rootErr) })
	if err == nil || !errors.Is(err, rootErr) {
		t.Fatalf("ExecuteSafely() error = %v, want wrapped root error", err)
	}
	if !strings.HasPrefix(err.Error(), "panic recovered: root cause") {
		t.Fatalf("unexpected error message: %v", err)
	}
}
