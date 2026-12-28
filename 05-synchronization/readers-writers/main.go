// Readers-writers: many may read a cache together, but a writer needs it alone.
package main

import (
	"fmt"
	"sync"
	"time"
)

const work = 100 * time.Millisecond

func main() {
	var mu sync.Mutex
	// RLock is shared by many readers; Lock is exclusive for one writer.
	var rw sync.RWMutex

	fmt.Printf("5 reads with Mutex:   %v\n", timeReads(&mu))
	fmt.Printf("5 reads with RWMutex: %v\n\n", timeReads(rw.RLocker()))

	cache := "old price"
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	start := time.Now()
	// A small helper that prints the elapsed time before each message.
	log := func(format string, args ...any) {
		fmt.Printf("%3dms  "+format+"\n", append([]any{time.Since(start).Milliseconds()}, args...)...)
	}

	rw.RLock() // a reader is already active
	log("reader 1 reading")

	wg.Go(func() {
		rw.Lock() // waits until every reader has finished
		defer rw.Unlock()
		log("writer updating")
		time.Sleep(work)
		cache = "new price"
	})

	time.Sleep(work)
	log("reader 1 read %q and finished", cache)
	// The last reader to leave lets the writer in.
	rw.RUnlock()
	time.Sleep(work / 2)

	rw.RLock() // waits while the writer holds the lock
	log("reader 2 read %q", cache)
	rw.RUnlock()
	wg.Wait()
}

// timeReads runs five readers at once and reports how long they take together.
func timeReads(lock sync.Locker) time.Duration {
	var wg sync.WaitGroup
	start := time.Now()
	for range 5 {
		wg.Go(func() {
			lock.Lock()
			defer lock.Unlock()
			time.Sleep(work)
		})
	}
	wg.Wait()
	return time.Since(start).Round(work)
}
