package support

import (
	"testing"
	"time"
)

func TestMeasureTime(t *testing.T) {
	duration := MeasureTime()
	time.Sleep(time.Nanosecond)
	elapsed := duration()
	if duration() <= 0 {
		t.Errorf("MeasureTime() elapsed = %v (should be > 0)", elapsed)
	}
}
