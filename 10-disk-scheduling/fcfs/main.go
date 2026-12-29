// FCFS disk scheduling: serve requests in the order they arrive.
package main

import "fmt"

const (
	start    = 53  // where the disk head is now
	lastDisk = 199 // tracks are numbered 0 to 199
)

// The same requests are used by every algorithm, so the results can be compared.
var requests = []int{98, 183, 37, 122, 14, 124, 65, 67}

func main() {
	report("FCFS:", requests) // no reordering at all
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
