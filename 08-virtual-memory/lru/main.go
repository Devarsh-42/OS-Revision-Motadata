// LRU page replacement: evict the page that was used longest ago.
package main

import (
	"fmt"
	"slices"
)

const frames = 3 // how many pages fit in memory

// The same page requests are used by every algorithm, so they can be compared.
var requests = []int{7, 0, 1, 2, 0, 3, 0, 4, 2, 3, 0, 3, 2, 1, 2, 0, 1, 7, 0, 1}

func main() {
	var memory []int // ordered from least to most recently used
	faults := 0

	for _, page := range requests {
		result := "hit  "
		if i := slices.Index(memory, page); i >= 0 {
			memory = slices.Delete(memory, i, i+1) // it moves to the end below
		} else {
			result = "FAULT"
			faults++
			if len(memory) == frames {
				memory = memory[1:] // drop the least recently used
			}
		}
		memory = append(memory, page) // now the most recently used
		fmt.Printf("page %d  %s  %v\n", page, result, memory)
	}
	fmt.Printf("\nLRU: %d page faults out of %d requests\n", faults, len(requests))
}
