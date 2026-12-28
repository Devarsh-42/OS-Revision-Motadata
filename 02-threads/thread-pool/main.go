// Thread pool: a fixed set of threads is reused for many jobs.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
)

func main() {
	const workers, total = 3, 10
	jobs := make(chan int)
	var wg sync.WaitGroup

	for w := 1; w <= workers; w++ {
		wg.Go(func() {
			runtime.LockOSThread()
			for job := range jobs { // sleeps here until there is work
				fmt.Printf("worker %d (TID=%d) started job %d\n", w, syscall.Gettid(), job)
				time.Sleep(100 * time.Millisecond) // pretend to work
			}
		})
	}

	for j := 1; j <= total; j++ {
		jobs <- j // blocks while all workers are busy
	}
	close(jobs)
	wg.Wait()

	fmt.Printf("%d jobs done by %d threads\n", total, workers)
}
