package calculator

import "testing"

func TestCalculateTotal(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		quantity int
		want     float64
	}{
		{name: "one item", price: 100, quantity: 1, want: 110},
		{name: "two items", price: 25, quantity: 2, want: 55},
		{name: "laptop", price: 1200.50, quantity: 1, want: 1320.55},
		{name: "zero quantity", price: 1200.50, quantity: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateTotal(tt.price, tt.quantity)
			if diff := got - tt.want; diff < -1e-9 || diff > 1e-9 {
				t.Errorf("CalculateTotal(%v, %d) = %.10f, want %.10f", tt.price, tt.quantity, got, tt.want)
			}
		})
	}
}
