package main

import (
	"fmt"

	"github.com/dustin/go-humanize"
)

func FormatBytes(b uint64) string {
	return humanize.Bytes(b)
}

func FormatNumber(n int) string {
	return humanize.Comma(int64(n))
}

func main() {
	fmt.Printf("1024 bytes = %s\n", FormatBytes(1024))
	fmt.Printf("1073741824 bytes = %s\n", FormatBytes(1073741824))
	fmt.Printf("1000000 -> %s\n", FormatNumber(1000000))
}
