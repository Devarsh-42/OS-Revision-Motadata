// Semaphore: allow at most N holders at once, like a database connection pool.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const connections, requests = 3, 9

	// A buffered channel works as a counting semaphore: its capacity is the limit.
	slots := make(chan struct{}, connections)
	// Counts how many requests hold a slot right now.
	var active atomic.Int32
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	start := time.Now()

	for r := 1; r <= requests; r++ {
		wg.Go(func() {
			slots <- struct{}{}        // acquire: blocks while all slots are taken
			defer func() { <-slots }() // release

			// Count ourselves in now, and count ourselves out when we return.
			n := active.Add(1)
			defer active.Add(-1)
			fmt.Printf("%3dms  request %d connected (%d/%d in use)\n",
				time.Since(start).Milliseconds(), r, n, connections)
			time.Sleep(100 * time.Millisecond) // run the query
		})
	}
	// Wait for all requests to finish.
	wg.Wait()
}
