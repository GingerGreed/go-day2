package logger

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Level is the severity of a log message.
type Level int

const (
	DEBUG Level = iota
	INFO
	WARNING
	ERROR
	FATAL
)

func (level Level) String() string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

var minLevel = DEBUG

// SetMinLevel sets the lowest severity that Log will print.
func SetMinLevel(level Level) {
	minLevel = level
}

// Log prints a message and optional arguments when level meets the filter.
func Log(level Level, msg string, args ...any) {
	if level < minLevel {
		return
	}
	parts := append([]any{msg}, args...)
	message := strings.TrimSuffix(fmt.Sprintln(parts...), "\n")
	fmt.Fprintf(os.Stdout, "%s [%s] %s\n", time.Now().UTC().Format(time.RFC3339), level, message)
}

func Debug(msg string, args ...any) {
	Log(DEBUG, msg, args...)
}

func Info(msg string, args ...any) {
	Log(INFO, msg, args...)
}

func Warning(msg string, args ...any) {
	Log(WARNING, msg, args...)
}

func Error(msg string, args ...any) {
	Log(ERROR, msg, args...)
}

// Fatal logs the message and then panics with msg.
func Fatal(msg string, args ...any) {
	Log(FATAL, msg, args...)
	panic(msg)
}
