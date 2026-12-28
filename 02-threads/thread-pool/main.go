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
	// A channel carries job numbers from main to the workers.
	jobs := make(chan int)
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup

	for w := 1; w <= workers; w++ {
		wg.Go(func() {
			// Each worker keeps its own kernel thread.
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
	// Closing the channel tells the workers there is no more work.
	close(jobs)
	// Wait for every worker to finish its last job.
	wg.Wait()

	fmt.Printf("%d jobs done by %d threads\n", total, workers)
}
