// Atomics: the CPU updates a counter in one indivisible step, without a lock.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// Two counters: an ordinary one and an atomic one.
	var plain int
	var safe atomic.Int64
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup

	// 100 goroutines, each counting 10,000 requests.
	for range 100 {
		wg.Go(func() {
			for range 10_000 {
				plain++     // three steps: read, add, write
				safe.Add(1) // one step
			}
		})
	}
	// Wait for every goroutine before printing.
	wg.Wait()

	fmt.Println("requests handled: 1000000")
	fmt.Println("plain counter:   ", plain)
	fmt.Println("atomic counter:  ", safe.Load())
}
