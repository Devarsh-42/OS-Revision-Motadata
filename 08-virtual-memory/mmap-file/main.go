// Memory-mapped file: read one part of a huge file without loading the rest.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
)

const size = 1 << 30 // 1 GB

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.CreateTemp("", "big-*.dat")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	// A sparse file: it looks 1 GB long but takes almost no disk space.
	if err := file.Truncate(size); err != nil {
		return err
	}
	// Put a message in the middle of it.
	if _, err := file.WriteAt([]byte("found me"), size/2); err != nil {
		return err
	}

	before := residentKB()
	// Map the whole file into our address space. Nothing is read yet.
	data, err := syscall.Mmap(int(file.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return err
	}
	defer syscall.Munmap(data)

	// Using the slice reads just the pages that are touched.
	message := string(data[size/2 : size/2+8])

	fmt.Printf("file size:         %d MB\n", size>>20)
	fmt.Printf("read from middle:  %q\n", message)
	fmt.Printf("RAM used for this: about %d kB\n", residentKB()-before)
	return nil
}

// residentKB returns how much of this process is in RAM.
func residentKB() int {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		log.Fatal(err)
	}
	kb := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fmt.Sscan(strings.Fields(line)[1], &kb)
		}
	}
	return kb
}
