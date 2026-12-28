// CPU-bound versus I/O-bound: more threads help waiting far more than computing.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
)

func main() {
	// The number of CPUs this program can use.
	cpus := runtime.NumCPU()
	tasks := 4 * cpus
	fmt.Printf("%d CPUs, %d tasks\n\n", cpus, tasks)
	fmt.Printf("%-8s %12s %12s\n", "threads", "CPU-bound", "I/O-bound")

	for _, threads := range []int{1, cpus, tasks} {
		fmt.Printf("%-8d %12v %12v\n", threads,
			run(threads, tasks, compute), run(threads, tasks, waitForIO))
	}
}

// run times how long a pool of threads takes to finish all the tasks.
func run(threads, tasks int, task func()) time.Duration {
	// Fill a queue with all the tasks before any thread starts.
	jobs := make(chan struct{}, tasks)
	for range tasks {
		jobs <- struct{}{}
	}
	close(jobs)

	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	start := time.Now()
	for range threads {
		wg.Go(func() {
			// Each worker keeps its own kernel thread.
			runtime.LockOSThread()
			for range jobs {
				task()
			}
		})
	}
	// Wait until every task is done, then measure the time.
	wg.Wait()
	return time.Since(start).Round(time.Millisecond)
}

// compute keeps a CPU busy.
func compute() {
	x := 1
	// Pure arithmetic: the thread needs a CPU the whole time.
	for i := range 20_000_000 {
		x = x*31 + i
	}
	runtime.KeepAlive(x)
}

// waitForIO blocks the thread in the kernel, like a slow disk or network call.
func waitForIO() {
	delay := syscall.NsecToTimespec((50 * time.Millisecond).Nanoseconds())
	// Sleep inside the kernel: the thread waits without using a CPU.
	for syscall.Nanosleep(&delay, &delay) == syscall.EINTR {
		// Interrupted by a signal: sleep for the time that is left.
	}
}
