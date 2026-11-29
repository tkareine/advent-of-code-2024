package support

import (
	"runtime"
	"sync/atomic"
	"testing"
)

func TestParallelize(t *testing.T) {
	numWork := 10
	workQueue := make(chan int, numWork)

	for n := range numWork {
		workQueue <- n
	}
	close(workQueue)

	result := new(atomic.Uint32)

	Parallelize(runtime.GOMAXPROCS(0), workQueue, func(workId uint, work int) {
		result.Add(uint32(workId))
	})

	if r := result.Load(); r != 45 {
		t.Errorf("Parallelize() worker: expecting result 45, not %d", r)
	}
}
