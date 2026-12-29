// Optimal page replacement: evict the page that will not be needed for the longest time.
package main

import (
	"fmt"
	"slices"
)

const frames = 3 // how many pages fit in memory

// The same page requests are used by every algorithm, so they can be compared.
var requests = []int{7, 0, 1, 2, 0, 3, 0, 4, 2, 3, 0, 3, 2, 1, 2, 0, 1, 7, 0, 1}

func main() {
	var memory []int
	faults := 0

	for i, page := range requests {
		if slices.Contains(memory, page) {
			fmt.Printf("page %d  hit    %v\n", page, memory)
			continue
		}
		faults++
		if len(memory) < frames {
			memory = append(memory, page)
		} else {
			// Look into the future, which a real system cannot do.
			memory[victim(memory, requests[i+1:])] = page
		}
		fmt.Printf("page %d  FAULT  %v\n", page, memory)
	}
	fmt.Printf("\nOptimal: %d page faults out of %d requests\n", faults, len(requests))
}

// victim returns the position of the page whose next use is furthest away.
func victim(memory, future []int) int {
	chosen, furthest := 0, -1
	for i, page := range memory {
		next := slices.Index(future, page)
		if next < 0 {
			return i // never needed again
		}
		if next > furthest {
			chosen, furthest = i, next
		}
	}
	return chosen
}
