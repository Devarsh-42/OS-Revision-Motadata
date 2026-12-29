// Object pool: reuse buffers instead of allocating a new one for every request.
package main

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
)

const (
	requests = 20_000
	size     = 32 << 10 // 32 KB per request
)

// New is called only when the pool has nothing to hand out.
var pool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func main() {
	fmt.Printf("%d requests, each needing a 32 KB buffer\n\n", requests)

	measure("new buffer", func() {
		work(new(bytes.Buffer))
	})
	measure("pooled buffer", func() {
		buf := pool.Get().(*bytes.Buffer) // borrow
		defer pool.Put(buf)               // give back
		buf.Reset()                       // it still holds the previous request's data
		work(buf)
	})
}

// work builds a response in the buffer.
func work(buf *bytes.Buffer) {
	buf.Grow(size)
	buf.WriteString("response")
}

// measure reports how much memory was allocated and how often the GC ran.
func measure(name string, request func()) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for range requests {
		request()
	}
	runtime.ReadMemStats(&after)

	fmt.Printf("%-14s allocated %4d MB, garbage collections: %d\n",
		name, (after.TotalAlloc-before.TotalAlloc)>>20, after.NumGC-before.NumGC)
}
