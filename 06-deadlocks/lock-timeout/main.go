// Recovery: if the second lock takes too long, release the first one and retry.
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Lock is a lock that can be given up on: a channel with room for one holder.
type Lock chan struct{}

func (l Lock) Acquire(timeout time.Duration) bool {
	select {
	// There was room in the channel, so we now hold the lock.
	case l <- struct{}{}:
		return true
	// Time ran out before the lock became free.
	case <-time.After(timeout):
		return false
	}
}

// Taking the value out of the channel frees the lock.
func (l Lock) Release() { <-l }

func transfer(name string, first, second Lock) {
	for attempt := 1; ; attempt++ {
		// Take the first lock, waiting as long as needed.
		first <- struct{}{}
		time.Sleep(50 * time.Millisecond)

		// Try for the second lock, but only for 100ms.
		if second.Acquire(100 * time.Millisecond) {
			fmt.Printf("%s: done on attempt %d\n", name, attempt)
			second.Release()
			first.Release()
			return
		}
		first.Release() // give up what we hold, which breaks the deadlock

		// A random pause stops both sides from retrying in step forever (livelock).
		pause := rand.N(200 * time.Millisecond)
		fmt.Printf("%s: timed out, released its lock, retrying in %v\n", name, pause.Round(time.Millisecond))
		time.Sleep(pause)
	}
}

func main() {
	a, b := make(Lock, 1), make(Lock, 1)

	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	wg.Go(func() { transfer("transfer A->B", a, b) })
	wg.Go(func() { transfer("transfer B->A", b, a) })
	wg.Wait()
}
