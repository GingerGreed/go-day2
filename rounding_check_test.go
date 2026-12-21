package rounding

import (
	"math"
	"testing"
)

func TestRounders(t *testing.T) {
	tests := []struct {
		name string
		got  float64
		want float64
	}{
		{"floor positive", FloorRounder{}.Round(3.14159, 2), 3.14},
		{"floor negative", FloorRounder{}.Round(-3.14159, 2), -3.15},
		{"ceil positive", CeilRounder{}.Round(3.14159, 2), 3.15},
		{"ceil negative", CeilRounder{}.Round(-3.14159, 2), -3.14},
		{"math positive", MathRounder{}.Round(3.15, 1), 3.2},
		{"math negative", MathRounder{}.Round(-3.15, 1), -3.2},
		{"math half away positive", MathRounder{}.Round(0.5, 0), 1},
		{"math half away negative", MathRounder{}.Round(-0.5, 0), -1},
		{"negative places become zero", MathRounder{}.Round(2.5, -1), 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if math.Abs(tt.got-tt.want) > 1e-9 {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestHelpers(t *testing.T) {
	if got := FormatFloat(3, 2); got != "3.00" {
		t.Errorf("FormatFloat() = %q, want %q", got, "3.00")
	}
	if got := TruncateToInt(-3.99); got != -3 {
		t.Errorf("TruncateToInt() = %d, want -3", got)
	}
	if got, err := StringToInt("42"); err != nil || got != 42 {
		t.Errorf("StringToInt(42) = %d, %v; want 42, nil", got, err)
	}
	if got, err := StringToInt(" 42"); err == nil || got != 0 {
		t.Errorf("StringToInt(invalid) = %d, %v; want 0 and an error", got, err)
	}
}
