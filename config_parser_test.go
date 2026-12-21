package configparser

import (
	"errors"
	"reflect"
	"strconv"
	"testing"
)

func TestParseConfig(t *testing.T) {
	got, err := ParseConfig(" # comment\n port = 8080 \nhost=local=host\n\n")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"port": "8080", "host": "local=host"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseConfig() = %#v, want %#v", got, want)
	}
}

func TestParseConfigEmptyAndInvalid(t *testing.T) {
	for _, input := range []string{"", "\n # only a comment\n"} {
		if _, err := ParseConfig(input); !errors.Is(err, ErrEmptyConfig) {
			t.Errorf("ParseConfig(%q) error = %v, want ErrEmptyConfig", input, err)
		}
	}

	for _, input := range []string{"\na=b\ninvalid", "a=b\n =value", "a=b\nport=  "} {
		_, err := ParseConfig(input)
		if !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("ParseConfig(%q) error = %v, want ErrInvalidConfig", input, err)
		}
		var parseErr *ParseError
		if !errors.As(err, &parseErr) || parseErr.Line == 0 {
			t.Errorf("ParseConfig(%q) error lacks line-aware ParseError: %v", input, err)
		}
	}
}

func TestParseConfigDuplicateKey(t *testing.T) {
	_, err := ParseConfig("port=8080\nhost=localhost\nport=3306")
	if !errors.Is(err, ErrDuplicateKey) {
		t.Fatalf("error = %v, want ErrDuplicateKey", err)
	}
	var parseErr *ParseError
	if !errors.As(err, &parseErr) || parseErr.Line != 3 || parseErr.Key != "port" {
		t.Fatalf("ParseError = %#v, want line 3 and key port", parseErr)
	}
}

func TestGetInt(t *testing.T) {
	config := map[string]string{"port": "8080", "bad": "x"}
	if got, err := GetInt(config, "port"); got != 8080 || err != nil {
		t.Errorf("GetInt(port) = %d, %v; want 8080, nil", got, err)
	}
	if _, err := GetInt(config, "missing"); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("missing-key error = %v, want ErrInvalidConfig", err)
	}
	if _, err := GetInt(config, "bad"); err == nil {
		t.Fatal("invalid integer should return an error")
	} else {
		var numberErr *strconv.NumError
		if !errors.As(err, &numberErr) {
			t.Errorf("error %v does not wrap *strconv.NumError", err)
		}
	}
}
