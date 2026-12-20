package utils

import "testing"

func TestCountBytes(t *testing.T) {
	if got := CountBytes("Hello"); got != 5 {
		t.Errorf("CountBytes(\"Hello\") = %d, want 5", got)
	}
	if got := CountBytes("Привет"); got != 12 {
		t.Errorf("CountBytes(\"Привет\") = %d, want 12", got)
	}
	if got := CountBytes("Hello 👋"); got != 10 {
		t.Errorf("CountBytes(\"Hello 👋\") = %d, want 10", got)
	}
}

func TestCountBytesEmptyString(t *testing.T) {
	if got := CountBytes(""); got != 0 {
		t.Errorf("CountBytes(\"\") = %d, want 0", got)
	}
}
