// Parallel speedup: split one large job across several threads.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	limit = 3_000_000
	chunk = 10_000
)

func main() {
	var base time.Duration
	fmt.Printf("counting primes below %d on %d CPUs\n\n", limit, runtime.NumCPU())

	for _, threads := range []int{1, 2, 4, runtime.NumCPU()} {
		start := time.Now()
		primes := countPrimes(threads)
		took := time.Since(start)
		if base == 0 {
			base = took
		}
		fmt.Printf("threads=%-3d primes=%d  time=%-8v speedup=%.1fx\n",
			threads, primes, took.Round(time.Millisecond), base.Seconds()/took.Seconds())
	}
}

func countPrimes(threads int) int64 {
	// "next" is the next unclaimed number; "total" is the count of primes.
	var next, total atomic.Int64
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	for range threads {
		wg.Go(func() {
			runtime.LockOSThread()
			// Each thread keeps taking the next unclaimed chunk of numbers.
			for {
				// Claim a block of numbers. Add is atomic, so no two threads get the same one.
				from := next.Add(chunk) - chunk
				if from >= limit {
					return
				}
				count := int64(0)
				for n := from; n < min(from+chunk, limit); n++ {
					if isPrime(n) {
						count++
					}
				}
				// Add this block's result to the shared total.
				total.Add(count)
			}
		})
	}
	wg.Wait()
	return total.Load()
}

func isPrime(n int64) bool {
	if n < 2 {
		return false
	}
	// A number is prime if nothing up to its square root divides it.
	for d := int64(2); d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}
