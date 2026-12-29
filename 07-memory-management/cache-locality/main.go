// Cache locality: memory that is read in order is much faster than memory read in jumps.
package main

import (
	"fmt"
	"time"
)

const n = 4096

func main() {
	// A 2D grid stored as one block: row 0 first, then row 1, and so on.
	grid := make([]int64, n*n)
	for i := range grid {
		grid[i] = 1
	}

	start := time.Now()
	sum := int64(0)
	for row := range n {
		for col := range n {
			sum += grid[row*n+col] // the next element is right beside this one
		}
	}
	fmt.Printf("row by row:       sum=%d in %v\n", sum, time.Since(start).Round(time.Millisecond))

	start = time.Now()
	sum = 0
	for col := range n {
		for row := range n {
			sum += grid[row*n+col] // jumps 32 KB every time, missing the CPU cache
		}
	}
	fmt.Printf("column by column: sum=%d in %v\n", sum, time.Since(start).Round(time.Millisecond))
}
