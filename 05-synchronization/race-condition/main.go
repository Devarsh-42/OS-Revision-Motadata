// Race condition: two requests read the same balance, and one update is lost.
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	balance := 0
	// A WaitGroup lets main wait for all the goroutines.
	var wg sync.WaitGroup

	// Start 1000 goroutines, each making one deposit at the same time.
	for range 1000 {
		wg.Go(func() {
			current := balance    // read
			runtime.Gosched()     // let another request run, to expose the bug
			balance = current + 1 // write, possibly over someone else's update
		})
	}
	// Wait for all deposits before reading the result.
	wg.Wait()

	fmt.Println("1000 deposits of 1")
	fmt.Println("expected balance: 1000")
	fmt.Println("actual balance:  ", balance)
}
