package configparser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrInvalidConfig = errors.New("invalid config")
	ErrEmptyConfig   = errors.New("empty config")
	ErrDuplicateKey  = errors.New("duplicate key")
)

// ParseError adds source location and a sentinel category to a config error.
type ParseError struct {
	Line int
	Key  string
	Msg  string
	Err  error
}

func (e *ParseError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Key == "" {
		return fmt.Sprintf("line %d: %s: %v", e.Line, e.Msg, e.Err)
	}
	return fmt.Sprintf("line %d: key %q: %s: %v", e.Line, e.Key, e.Msg, e.Err)
}

func (e *ParseError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ParseConfig parses non-empty key=value lines, ignoring blanks and comments.
func ParseConfig(src string) (map[string]string, error) {
	config := make(map[string]string)
	dataFound := false

	for lineNumber, rawLine := range strings.Split(src, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		dataFound = true

		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		lineNumber++
		if !found {
			return nil, &ParseError{Line: lineNumber, Msg: "missing '='", Err: ErrInvalidConfig}
		}
		if key == "" {
			return nil, &ParseError{Line: lineNumber, Msg: "key is empty", Err: ErrInvalidConfig}
		}
		if value == "" {
			return nil, &ParseError{Line: lineNumber, Key: key, Msg: "value is empty", Err: ErrInvalidConfig}
		}
		if _, exists := config[key]; exists {
			return nil, &ParseError{Line: lineNumber, Key: key, Msg: fmt.Sprintf("key %q already defined", key), Err: ErrDuplicateKey}
		}
		config[key] = value
	}

	if !dataFound {
		return nil, ErrEmptyConfig
	}
	return config, nil
}

// GetInt reads key from config and parses its value as a base-10 integer.
func GetInt(config map[string]string, key string) (int, error) {
	value, found := config[key]
	if !found {
		return 0, fmt.Errorf("key %q not found: %w", key, ErrInvalidConfig)
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("key %q: %w", key, err)
	}
	return parsed, nil
}
