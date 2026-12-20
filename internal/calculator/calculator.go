package calculator

const taxMultiplier = 1.10

func CalculateTotal(price float64, quantity int) float64 {
	return price * float64(quantity) * taxMultiplier
}
