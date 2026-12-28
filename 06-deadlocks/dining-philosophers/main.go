// Dining philosophers: five threads share five forks without deadlocking.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	const n, meals = 5, 3
	// Each fork is a lock: only one philosopher can hold it.
	var forks [n]sync.Mutex
	var eaten [n]int
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup

	for p := range n {
		wg.Go(func() {
			left, right := p, (p+1)%n
			// If everyone took the left fork first, all could wait forever for the right.
			// Taking the lower-numbered fork first makes such a circle impossible.
			first, second := min(left, right), max(left, right)
			for range meals {
				// Pick up both forks, eat, then put them down.
				forks[first].Lock()
				forks[second].Lock()
				eaten[p]++
				time.Sleep(10 * time.Millisecond) // eating
				forks[second].Unlock()
				forks[first].Unlock()
			}
		})
	}
	// Wait until every philosopher has finished all meals.
	wg.Wait()

	for p, count := range eaten {
		fmt.Printf("philosopher %d ate %d times\n", p, count)
	}
}
