package safeexecutor

import "fmt"

// ExecuteSafely invokes fn once and converts any panic into an error.
func ExecuteSafely(fn func()) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if panicErr, ok := recovered.(error); ok {
				err = fmt.Errorf("panic recovered: %w", panicErr)
				return
			}
			err = fmt.Errorf("panic recovered: %v", recovered)
		}
	}()

	fn()
	return nil
}
