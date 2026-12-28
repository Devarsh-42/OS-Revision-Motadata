// Prevention: always lock accounts in the same order, so no cycle of waiting can form.
package main

import (
	"fmt"
	"sync"
)

type Account struct {
	ID      int
	Balance int
	mu      sync.Mutex
}

func transfer(from, to *Account, amount int) {
	// Lock the lower ID first, whichever direction the money moves.
	first, second := from, to
	if second.ID < first.ID {
		first, second = second, first
	}
	// Everyone takes the two locks in this same order.
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	// Both locks are held, so it is safe to move the money.
	from.Balance -= amount
	to.Balance += amount
}

func main() {
	a, b := &Account{ID: 1, Balance: 10000}, &Account{ID: 2, Balance: 10000}

	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	// Run many opposite transfers at once to stress the locking.
	for range 1000 {
		wg.Go(func() { transfer(a, b, 5) })
		wg.Go(func() { transfer(b, a, 3) })
	}
	wg.Wait()

	fmt.Println("2000 transfers in both directions finished without deadlock")
	fmt.Printf("A=%d B=%d total=%d\n", a.Balance, b.Balance, a.Balance+b.Balance)
}
