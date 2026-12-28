// Threads share the process's global memory, but each has its own stack.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// A global variable: there is one copy, visible to every thread.
var shared = 100

func main() {
	var wg, ready sync.WaitGroup
	var mu sync.Mutex // one thread at a time (see 05-synchronization)

	ready.Add(3)
	for range 3 {
		wg.Go(func() {
			// Keep this goroutine on its own kernel thread.
			runtime.LockOSThread()
			// Lock so that only one thread changes "shared" at a time.
			mu.Lock()

			local := 100 // lives on this thread's stack
			local++
			shared++

			// Converting to uintptr keeps local on the stack instead of the heap.
			fmt.Printf("TID=%d  &shared=%p shared=%d  &local=%#x local=%d\n",
				syscall.Gettid(), &shared, shared, uintptr(unsafe.Pointer(&local)), local)

			mu.Unlock()

			// Stay alive until all three have printed, so no stack is reused.
			ready.Done()
			ready.Wait()
		})
	}
	// Wait for all three threads to finish.
	wg.Wait()

	fmt.Printf("main sees shared=%d\n", shared)
}
