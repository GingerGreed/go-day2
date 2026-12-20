package main

import (
	"fmt"

	"day2/pkg/utils"
)

func main() {
	text := "Привет"
	fmt.Printf("CountBytes(%q) = %d\n", text, utils.CountBytes(text))
}
