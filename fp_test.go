package fp

import (
	"reflect"
	"testing"
)

func TestFunctionalHelpers(t *testing.T) {
	original := []int{-2, -1, 0, 1, 2, 3}
	if got, want := FilterPositive(original), []int{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("FilterPositive() = %v, want %v", got, want)
	}
	if got, want := SquareAll(original), []int{4, 1, 0, 1, 4, 9}; !reflect.DeepEqual(got, want) {
		t.Errorf("SquareAll() = %v, want %v", got, want)
	}
	if got := Sum(original); got != 3 {
		t.Errorf("Sum() = %d, want 3", got)
	}
	if !reflect.DeepEqual(original, []int{-2, -1, 0, 1, 2, 3}) {
		t.Errorf("input slice was modified: %v", original)
	}
}

func TestHigherOrderFunctions(t *testing.T) {
	values := []int{1, 2, 3, 4}
	if got, want := FilterInt(values, func(x int) bool { return x%2 == 0 }), []int{2, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("FilterInt() = %v, want %v", got, want)
	}
	if got, want := MapInt(values, func(x int) int { return x * 2 }), []int{2, 4, 6, 8}; !reflect.DeepEqual(got, want) {
		t.Errorf("MapInt() = %v, want %v", got, want)
	}
	if got := ReduceInt(values, 10, func(acc, x int) int { return acc + x }); got != 20 {
		t.Errorf("ReduceInt() = %d, want 20", got)
	}
}
