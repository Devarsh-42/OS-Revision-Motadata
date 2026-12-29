// Memory leak: keeping a small slice of a big buffer keeps the whole buffer alive.
package main

import (
	"fmt"
	"runtime"
	"slices"
)

const requests = 100

func main() {
	leaky := handle(func(body []byte) []byte {
		return body[:16] // still points into the 1 MB buffer
	})
	fixed := handle(func(body []byte) []byte {
		return slices.Clone(body[:16]) // copies 16 bytes, so the buffer can be freed
	})

	fmt.Printf("%d requests of 1 MB, keeping 16 bytes of each\n\n", requests)
	fmt.Printf("slicing: %3d MB still in use\n", leaky)
	fmt.Printf("copying: %3d MB still in use\n", fixed)
}

// handle simulates requests and returns how much heap memory stays in use.
func handle(header func(body []byte) []byte) uint64 {
	before := heapInUse()

	var kept [][]byte // like a cache or a log of recent requests
	for range requests {
		body := make([]byte, 1<<20) // 1 MB
		kept = append(kept, header(body))
	}

	after := heapInUse()
	runtime.KeepAlive(kept) // "kept" must not be freed before we measure
	return (after - min(before, after)) >> 20
}

func heapInUse() uint64 {
	runtime.GC() // free everything that is no longer referenced
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}
