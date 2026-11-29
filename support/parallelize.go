package support

import (
	"sync"
)

type Worker[W any] func(workId uint, work W)

func Parallelize[W any](maxParallelism int, workQueue chan W, worker Worker[W]) {
	semaphore := make(chan bool, maxParallelism)
	var wg sync.WaitGroup
	workId := uint(0)

	for {
		semaphore <- true

		work, ok := <-workQueue

		if !ok {
			break
		}

		wid := workId

		wg.Go(func() {
			worker(wid, work)
			<-semaphore
		})

		workId += 1
	}

	wg.Wait()
}
