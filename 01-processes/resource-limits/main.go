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
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("open-file limit: soft=%d hard=%d\n", limit.Cur, limit.Max)

	// Lower the soft limit so that it is quick to reach.
	limit.Cur = 20
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("soft limit lowered to %d\n", limit.Cur)

	var files []*os.File
	for {
		f, err := os.Open("/dev/null")
		if errors.Is(err, syscall.EMFILE) {
			fmt.Printf("after %d more files: %v\n", len(files), err)
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		files = append(files, f) // never closed: this is a descriptor leak
	}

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
