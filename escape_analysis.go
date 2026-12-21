package escape_analysis

// LargeObject contains fields used to demonstrate escape analysis.
type LargeObject struct {
	ID   int
	Name string
	Data []int
}

// CreateSmallObject returns a value with a ten-element zero-filled Data slice.
func CreateSmallObject() LargeObject {
	return LargeObject{
		ID:   1,
		Name: "StackObject",
		Data: make([]int, 10),
	}
}

// CreateLargeObject returns a pointer to an object with a 10,000-element slice.
func CreateLargeObject() *LargeObject {
	return &LargeObject{
		ID:   2,
		Name: "HeapObject",
		Data: make([]int, 10000),
	}
}

// ProcessByValue returns the sum of obj.Data without changing obj.
func ProcessByValue(obj LargeObject) int {
	return sum(obj.Data)
}

// ProcessByPointer returns the sum of obj.Data and increments obj.ID.
func ProcessByPointer(obj *LargeObject) int {
	if obj == nil {
		return 0
	}
	obj.ID++
	return sum(obj.Data)
}

// ForceEscape returns a pointer to a local value, which must escape to the heap.
func ForceEscape() *int {
	value := 42
	return &value
}

func sum(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}
