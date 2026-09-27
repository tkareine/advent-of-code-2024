package support

import (
	"time"
)

func MeasureTime() func() time.Duration {
	start := time.Now()
	return func() time.Duration { return time.Since(start) }
}
