// Mutex: only one request at a time may read and update the balance.
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	balance := 0
	// The mutex that protects "balance".
	var mu sync.Mutex
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup

	for range 1000 {
		wg.Go(func() {
			// Wait here until no one else holds the lock.
			mu.Lock()
			// Release the lock when this function returns.
			defer mu.Unlock()

			// The critical section: the same steps as in race-condition.
			current := balance
			runtime.Gosched()
			balance = current + 1
		})
	}
	// Wait for all deposits before reading the result.
	wg.Wait()

	fmt.Println("1000 deposits of 1")
	fmt.Println("expected balance: 1000")
	fmt.Println("actual balance:  ", balance)
}
