package fp

// FilterInt returns a new slice with values accepted by pred.
func FilterInt(slice []int, pred func(int) bool) []int {
	result := make([]int, 0, len(slice))
	for _, value := range slice {
		if pred(value) {
			result = append(result, value)
		}
	}
	return result
}

// MapInt applies mapper to every value and returns the results in a new slice.
func MapInt(slice []int, mapper func(int) int) []int {
	result := make([]int, len(slice))
	for i, value := range slice {
		result[i] = mapper(value)
	}
	return result
}

// ReduceInt folds slice into one value, starting from initial.
func ReduceInt(slice []int, initial int, reducer func(acc, x int) int) int {
	result := initial
	for _, value := range slice {
		result = reducer(result, value)
	}
	return result
}

// FilterPositive returns only values greater than zero using FilterInt.
func FilterPositive(nums []int) []int {
	return FilterInt(nums, func(value int) bool { return value > 0 })
}

// SquareAll squares every value using MapInt.
func SquareAll(nums []int) []int {
	return MapInt(nums, func(value int) int { return value * value })
}

// Sum returns the sum of nums using ReduceInt.
func Sum(nums []int) int {
	return ReduceInt(nums, 0, func(acc, value int) int { return acc + value })
}
