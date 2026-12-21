package defertimer

import (
	"fmt"
	"io"
	"time"
)

// WithTiming wraps f and writes the duration of each call to out.
func WithTiming(name string, out io.Writer, f func()) func() {
	return func() {
		start := time.Now()
		defer func() {
			_, _ = fmt.Fprintf(out, "%s completed in %s\n", name, time.Since(start))
		}()
		f()
	}
}
