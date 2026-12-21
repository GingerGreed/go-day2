package rounding

import (
	"fmt"
	"math"
	"strconv"
)

// FloorRounder rounds values toward negative infinity.
type FloorRounder struct{}

// CeilRounder rounds values toward positive infinity.
type CeilRounder struct{}

// MathRounder rounds halves away from zero.
type MathRounder struct{}

// Round rounds value down to places decimal places.
func (FloorRounder) Round(value float64, places int) float64 {
	factor := roundingFactor(places)
	return math.Floor(value*factor) / factor
}

// Round rounds value up to places decimal places.
func (CeilRounder) Round(value float64, places int) float64 {
	factor := roundingFactor(places)
	return math.Ceil(value*factor) / factor
}

// Round rounds value to places decimal places, with halves away from zero.
func (MathRounder) Round(value float64, places int) float64 {
	factor := roundingFactor(places)
	return math.Round(value*factor) / factor
}

// FormatFloat formats value with exactly places digits after the decimal point.
func FormatFloat(value float64, places int) string {
	if places < 0 {
		places = 0
	}
	return fmt.Sprintf("%.*f", places, value)
}

// StringToInt parses s as a base-10 int.
func StringToInt(s string) (int, error) {
	value, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return value, nil
}

// TruncateToInt drops the fractional part, truncating toward zero.
func TruncateToInt(value float64) int {
	return int(value)
}

func roundingFactor(places int) float64 {
	if places < 0 {
		places = 0
	}
	return math.Pow(10, float64(places))
}
