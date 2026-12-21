package escape_analysis

import (
	"runtime"
	"testing"
)

var sinkInt int

func TestObjectCreationAndProcessing(t *testing.T) {
	small := CreateSmallObject()
	if small.ID != 1 || small.Name != "StackObject" || len(small.Data) != 10 {
		t.Fatalf("unexpected small object: %#v", small)
	}
	large := CreateLargeObject()
	if large.ID != 2 || large.Name != "HeapObject" || len(large.Data) != 10000 {
		t.Fatalf("unexpected large object: %#v", large)
	}
	large.Data[3] = 7
	if got := ProcessByValue(*large); got != 7 {
		t.Errorf("ProcessByValue() = %d, want 7", got)
	}
	if got := ProcessByPointer(large); got != 7 || large.ID != 3 {
		t.Errorf("ProcessByPointer() = %d, ID = %d; want 7, 3", got, large.ID)
	}
	if got := ForceEscape(); got == nil || *got != 42 {
		t.Errorf("ForceEscape() = %v, want pointer to 42", got)
	}
}

func BenchmarkCreateObjects(b *testing.B) {
	b.Run("SmallObject", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			obj := CreateSmallObject()
			runtime.KeepAlive(obj)
		}
	})

	b.Run("LargeObject", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			obj := CreateLargeObject()
			runtime.KeepAlive(obj)
		}
	})
}

func BenchmarkProcessMethods(b *testing.B) {
	small := CreateSmallObject()
	large := CreateLargeObject()

	b.Run("ByValue", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			sinkInt = ProcessByValue(small)
		}
	})

	b.Run("ByPointer", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			sinkInt = ProcessByPointer(large)
		}
	})
}
