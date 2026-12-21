package pointers

import "errors"

// Mutate increases the pointed-to integer by 10.
func Mutate(ptr *int) error {
	if ptr == nil {
		return errors.New("nil pointer")
	}
	*ptr += 10
	return nil
}

// ReverseString reverses the pointed-to string in place, preserving Unicode runes.
func ReverseString(str *string) error {
	if str == nil {
		return errors.New("nil pointer")
	}
	runes := []rune(*str)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		runes[left], runes[right] = runes[right], runes[left]
	}
	*str = string(runes)
	return nil
}
