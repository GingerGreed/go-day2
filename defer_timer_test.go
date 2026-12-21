package defertimer

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestWithTimingRunsAndLogsEachCall(t *testing.T) {
	var out bytes.Buffer
	calls := 0
	wrapped := WithTiming("work", &out, func() { calls++ })
	wrapped()
	wrapped()

	if calls != 2 {
		t.Fatalf("wrapped function called %d times, want 2", calls)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d log lines, want 2: %q", len(lines), out.String())
	}
	for _, line := range lines {
		const prefix = "work completed in "
		if !strings.HasPrefix(line, prefix) {
			t.Errorf("log line %q does not start with %q", line, prefix)
			continue
		}
		if _, err := time.ParseDuration(strings.TrimPrefix(line, prefix)); err != nil {
			t.Errorf("duration in %q is invalid: %v", line, err)
		}
	}
}

func TestWithTimingLogsAndPropagatesPanic(t *testing.T) {
	var out bytes.Buffer
	wrapped := WithTiming("panic-task", &out, func() { panic("boom") })

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		wrapped()
	}()

	if recovered != "boom" {
		t.Fatalf("recovered %v, want boom", recovered)
	}
	if !strings.HasPrefix(out.String(), "panic-task completed in ") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatalf("panic path did not write a complete timing line: %q", fmt.Sprint(out.String()))
	}
}
