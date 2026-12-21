package temperature

import (
	"math"
	"testing"
)

func TestTemperatureConversionsAndMinimum(t *testing.T) {
	tests := []struct {
		name        string
		temperature Temperature
		celsius     float64
		fahrenheit  float64
		kelvin      float64
		text        string
	}{
		{"celsius", NewCelsius(25), 25, 77, 298.15, "25.0°C"},
		{"fahrenheit", NewFahrenheit(98.6), 37, 98.6, 310.15, "37.0°C"},
		{"kelvin", NewKelvin(0), absoluteZeroCelsius, -459.67, 0, "-273.1°C"},
		{"clamped celsius", NewCelsius(-300), absoluteZeroCelsius, -459.67, 0, "-273.1°C"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.temperature.Celsius(); math.Abs(got-tt.celsius) > 1e-9 {
				t.Errorf("Celsius() = %v, want %v", got, tt.celsius)
			}
			if got := tt.temperature.Fahrenheit(); math.Abs(got-tt.fahrenheit) > 1e-9 {
				t.Errorf("Fahrenheit() = %v, want %v", got, tt.fahrenheit)
			}
			if got := tt.temperature.Kelvin(); math.Abs(got-tt.kelvin) > 1e-9 {
				t.Errorf("Kelvin() = %v, want %v", got, tt.kelvin)
			}
			if got := tt.temperature.String(); got != tt.text {
				t.Errorf("String() = %q, want %q", got, tt.text)
			}
		})
	}
}
