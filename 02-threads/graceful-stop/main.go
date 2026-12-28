// Graceful stop: a thread is asked to stop and finishes its current job first.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

func main() {
	// Cancelled by Ctrl+C, by SIGTERM, or after one second.
	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	// Add a time limit on top of the signal handling.
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ {
		wg.Go(func() {
			runtime.LockOSThread()
			worker(ctx, w)
		})
	}

	// Pause here until the context is cancelled.
	<-ctx.Done()
	fmt.Printf("main: stop requested (%v), waiting for workers\n", ctx.Err())
	// Do not exit until every worker has finished its current job.
	wg.Wait()
	fmt.Println("main: all workers stopped")
}

func worker(ctx context.Context, id int) {
	for job := 1; ; job++ {
		// Check between jobs, never in the middle of one.
		if ctx.Err() != nil {
			fmt.Printf("worker %d (TID=%d): stopped after %d jobs\n", id, syscall.Gettid(), job-1)
			return
		}
		time.Sleep(300 * time.Millisecond) // one job
	}
}
