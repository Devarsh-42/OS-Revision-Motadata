// Deadlock: two transfers lock the same accounts in opposite order and wait forever.
package main

import (
	"fmt"
	"sync"
	"time"
)

// Each account has its own lock.
type Account struct {
	Name string
	mu   sync.Mutex
}

func transfer(from, to *Account) {
	// Lock the account we take money from.
	from.mu.Lock()
	defer from.mu.Unlock()
	fmt.Printf("transfer %s->%s: locked %s\n", from.Name, to.Name, from.Name)
	time.Sleep(100 * time.Millisecond) // gives the other transfer time to lock its first account

	fmt.Printf("transfer %s->%s: waiting for %s\n", from.Name, to.Name, to.Name)
	// Now lock the other account. With opposite transfers, this waits forever.
	to.mu.Lock()
	defer to.mu.Unlock()
}

func main() {
	a, b := &Account{Name: "A"}, &Account{Name: "B"}

	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	// Two transfers in opposite directions, running at the same time.
	wg.Go(func() { transfer(a, b) })
	wg.Go(func() { transfer(b, a) })

	// "done" is closed if both transfers finish.
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	// Wait for whichever comes first: success, or one second passing.
	select {
	case <-done:
		fmt.Println("both transfers finished")
	case <-time.After(time.Second):
		fmt.Println("\nDEADLOCK: each transfer holds the lock the other one needs")
	}
}
