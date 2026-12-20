package main

import (
	"fmt"

	"day2/pkg/handler"
)

func main() {
	processing, total := handler.ProcessOrder("Laptop", 1200.50, 1)
	fmt.Println(processing)
	fmt.Println(total)

	processing, total = handler.ProcessOrder("Mouse", 25.00, 2)
	fmt.Println(processing)
	fmt.Println(total)
}
