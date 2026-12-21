package logger

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = oldStdout }()

	fn()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	return string(output)
}

func TestLogFiltersAndFormatsVariadicArguments(t *testing.T) {
	SetMinLevel(INFO)
	defer SetMinLevel(DEBUG)
	output := captureStdout(t, func() {
		Debug("hidden")
		Info("user", "id=", 42)
	})
	if strings.Contains(output, "hidden") {
		t.Fatalf("filtered debug message was printed: %q", output)
	}
	line := strings.TrimSuffix(output, "\n")
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 {
		t.Fatalf("unexpected log line: %q", line)
	}
	if _, err := time.Parse(time.RFC3339, parts[0]); err != nil {
		t.Errorf("invalid timestamp %q: %v", parts[0], err)
	}
	if parts[1] != "[INFO]" || parts[2] != "user id= 42" {
		t.Errorf("log line = %q, want [INFO] user id= 42", line)
	}
}

func TestFatalLogsThenPanicsWithOnlyMessage(t *testing.T) {
	SetMinLevel(DEBUG)
	var panicValue any
	output := captureStdout(t, func() {
		defer func() { panicValue = recover() }()
		Fatal("failed", "code=", 500)
	})
	if panicValue != "failed" {
		t.Fatalf("Fatal panic = %v, want only message", panicValue)
	}
	if !strings.Contains(output, "[FATAL] failed code= 500\n") {
		t.Fatalf("Fatal did not log the full message: %q", output)
	}
}

func TestLevelString(t *testing.T) {
	if Level(999).String() != "UNKNOWN" {
		t.Errorf("unknown level String() = %q", Level(999).String())
	}
}
