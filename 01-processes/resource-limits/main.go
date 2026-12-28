// Resource limits: the kernel caps how many files a process may have open.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"syscall"
)

func main() {
	// Cur is the soft limit in force now; Max is the ceiling (hard limit).
	var limit syscall.Rlimit
	// Ask the kernel for the current open-file limit.
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("open-file limit: soft=%d hard=%d\n", limit.Cur, limit.Max)

	// Lower the soft limit so that it is quick to reach.
	limit.Cur = 20
	// Tell the kernel to apply the new, lower limit.
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("soft limit lowered to %d\n", limit.Cur)

	var files []*os.File
	for {
		// Each open file uses one file descriptor.
		f, err := os.Open("/dev/null")
		// EMFILE is the kernel error "too many open files".
		if errors.Is(err, syscall.EMFILE) {
			fmt.Printf("after %d more files: %v\n", len(files), err)
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		files = append(files, f) // never closed: this is a descriptor leak
	}

	// Closing a file gives its descriptor back.
	for _, f := range files {
		f.Close()
	}
	f, err := os.Open("/dev/null")
	if err != nil {
		log.Fatal(err)
	}
	f.Close()
	fmt.Println("after closing them, opening works again")
}
