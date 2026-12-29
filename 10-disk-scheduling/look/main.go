// LOOK: like SCAN, but turn around at the last request instead of the disk edge.
package main

import (
	"fmt"
	"slices"
)

const (
	start    = 53  // where the disk head is now
	lastDisk = 199 // tracks are numbered 0 to 199
)

// The same requests are used by every algorithm, so the results can be compared.
var requests = []int{98, 183, 37, 122, 14, 124, 65, 67}

func main() {
	below, above := split()
	slices.Reverse(below)

	path := append(above, below...) // no trip to the edge of the disk
	report("LOOK:", path)
}

// split sorts the requests and divides them into those below and at or above the head.
func split() (below, above []int) {
	sorted := slices.Sorted(slices.Values(requests))
	i, _ := slices.BinarySearch(sorted, start)
	return sorted[:i], sorted[i:]
}

// report prints the path of the head and the total distance it travelled.
func report(name string, path []int) {
	total, head := 0, start
	for _, track := range path {
		total += max(track-head, head-track) // the distance, whichever direction
		head = track
	}
	fmt.Println(name, "head starts at", start)
	fmt.Println("path:", path)
	fmt.Println("total head movement:", total, "tracks")
}
