// FIFO page replacement: evict the page that was loaded first.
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
	oldest, faults := 0, 0

	for _, page := range requests {
		if slices.Contains(memory, page) {
			fmt.Printf("page %d  hit    %v\n", page, memory)
			continue
		}
		faults++ // the page is not in memory
		if len(memory) < frames {
			memory = append(memory, page)
		} else {
			memory[oldest] = page // replace the one that has been here longest
			oldest = (oldest + 1) % frames
		}
		fmt.Printf("page %d  FAULT  %v\n", page, memory)
	}
	fmt.Printf("\nFIFO: %d page faults out of %d requests\n", faults, len(requests))
}
