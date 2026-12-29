// Shortest Seek Time First: always serve the request nearest to the head.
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
	pending := slices.Clone(requests)
	var path []int

	for head := start; len(pending) > 0; {
		// Find the pending track closest to where the head is now.
		nearest := 0
		for i, track := range pending {
			if max(track-head, head-track) < max(pending[nearest]-head, head-pending[nearest]) {
				nearest = i
			}
		}
		head = pending[nearest]
		path = append(path, head)
		pending = slices.Delete(pending, nearest, nearest+1)
	}
	report("SSTF:", path)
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
