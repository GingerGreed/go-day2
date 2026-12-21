package temperature

import "fmt"

const absoluteZeroCelsius = -273.15

// Temperature stores a temperature internally in degrees Celsius.
type Temperature struct {
	celsius float64
}

// NewCelsius creates a temperature from degrees Celsius.
func NewCelsius(c float64) Temperature {
	return Temperature{celsius: clampCelsius(c)}
}

// NewFahrenheit creates a temperature from degrees Fahrenheit.
func NewFahrenheit(f float64) Temperature {
	return NewCelsius((f - 32) * 5 / 9)
}

// NewKelvin creates a temperature from kelvins.
func NewKelvin(k float64) Temperature {
	return NewCelsius(k + absoluteZeroCelsius)
}

// Celsius returns the temperature in degrees Celsius.
func (t Temperature) Celsius() float64 {
	return clampCelsius(t.celsius)
}

// Fahrenheit returns the temperature in degrees Fahrenheit.
func (t Temperature) Fahrenheit() float64 {
	return t.Celsius()*9/5 + 32
}

// Kelvin returns the temperature in kelvins.
func (t Temperature) Kelvin() float64 {
	return t.Celsius() - absoluteZeroCelsius
}

// String formats the temperature in Celsius to one decimal place.
func (t Temperature) String() string {
	return fmt.Sprintf("%.1f°C", t.Celsius())
}

func clampCelsius(c float64) float64 {
	if c < absoluteZeroCelsius {
		return absoluteZeroCelsius
	}
	return c
}
