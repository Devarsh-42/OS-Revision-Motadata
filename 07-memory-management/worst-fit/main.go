// Worst fit: take the largest free block, leaving a large remainder.
package main

import "fmt"

// better reports whether a block of this size beats the best one found so far.
func better(size, best int) bool {
	return size > best // larger leaves more over
}

func main() {
	free := []int{100, 500, 200, 300, 600} // sizes of the free blocks, in KB
	requests := []int{212, 417, 112, 426}

	fmt.Println("Worst fit, free blocks", free)
	for _, want := range requests {
		chosen := -1
		for i, size := range free {
			// A candidate must be big enough, and beat the current choice.
			if size >= want && (chosen < 0 || better(size, free[chosen])) {
				chosen = i
			}
		}
		if chosen < 0 {
			fmt.Printf("%d KB: FAILED, no single block is big enough\n", want)
			continue
		}
		fmt.Printf("%d KB: block %d (%d KB), %d KB left\n", want, chosen, free[chosen], free[chosen]-want)
		free[chosen] -= want // the rest of the block stays free
	}

	total := 0
	for _, size := range free {
		total += size
	}
	// Free memory split into small pieces is called external fragmentation.
	fmt.Println("free blocks now", free, "total", total, "KB")
}
