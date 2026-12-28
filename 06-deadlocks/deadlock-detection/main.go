// Detection: find a cycle in the wait-for graph and cancel one transaction, as databases do.
package main

import (
	"fmt"
	"maps"
	"slices"
)

// graph maps each transaction to the transactions it is waiting for.
type graph map[int][]int

// findCycle does a depth-first search and returns the first cycle it meets.
func findCycle(g graph) []int {
	finished := map[int]bool{}
	// "path" is the chain of waits being followed right now.
	var path []int

	var visit func(t int) []int
	visit = func(t int) []int {
		if i := slices.Index(path, t); i >= 0 {
			return path[i:] // we came back to a transaction on the current path
		}
		if finished[t] {
			return nil
		}
		// Step into this transaction, then follow everything it waits for.
		path = append(path, t)
		for _, next := range g[t] {
			if cycle := visit(next); cycle != nil {
				return cycle
			}
		}
		// No cycle through here: step back and remember it as checked.
		path = path[:len(path)-1]
		finished[t] = true
		return nil
	}

	for _, t := range slices.Sorted(maps.Keys(g)) {
		if cycle := visit(t); cycle != nil {
			return cycle
		}
	}
	return nil
}

func main() {
	// T1 waits for T2, T2 for T3, T3 for T1 (a circle), and T4 for T1.
	g := graph{1: {2}, 2: {3}, 3: {1}, 4: {1}}
	for _, t := range slices.Sorted(maps.Keys(g)) {
		fmt.Printf("T%d waits for T%d\n", t, g[t][0])
	}

	for cycle := findCycle(g); cycle != nil; cycle = findCycle(g) {
		victim := slices.Max(cycle) // the newest transaction has done the least work
		fmt.Printf("\ndeadlock among transactions %v\ncancelling T%d\n", cycle, victim)

		// Remove the cancelled transaction and every wait that pointed at it.
		delete(g, victim)
		for t := range g {
			g[t] = slices.DeleteFunc(g[t], func(other int) bool { return other == victim })
		}
	}
	fmt.Println("no deadlock left")
}
