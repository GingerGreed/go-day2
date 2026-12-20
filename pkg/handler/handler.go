package handler

import (
	"fmt"

	"day2/internal/calculator"
)

func ProcessOrder(item string, price float64, qty int) (string, string) {
	total := calculator.CalculateTotal(price, qty)
	return fmt.Sprintf("Processing order for %d x %s", qty, item),
		fmt.Sprintf("Total amount: %.2f", total)
}
