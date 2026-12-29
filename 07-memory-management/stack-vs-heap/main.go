// Stack versus heap: where a variable lives changes what it costs.
package main

import (
	"fmt"
	"testing"
)

type User struct {
	ID      int
	Profile [256]byte
}

// The value is copied back to the caller, so it can stay on the stack.
//
//go:noinline
func onStack(id int) User {
	return User{ID: id}
}

// The pointer outlives the function, so the compiler must put User on the heap.
//
//go:noinline
func onHeap(id int) *User {
	return &User{ID: id}
}

func main() {
	total := 0

	// AllocsPerRun counts how many heap allocations one call makes.
	stack := testing.AllocsPerRun(1000, func() { u := onStack(1); total += u.ID })
	heap := testing.AllocsPerRun(1000, func() { u := onHeap(1); total += u.ID })

	fmt.Printf("return a value:   %.0f heap allocations per call\n", stack)
	fmt.Printf("return a pointer: %.0f heap allocations per call\n", heap)
	fmt.Println("\nevery heap allocation is later work for the garbage collector")
}
