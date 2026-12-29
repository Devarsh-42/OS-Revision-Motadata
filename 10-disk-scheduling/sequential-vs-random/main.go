// Sequential versus random reads: the same data, read in a different order.
package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"syscall"
	"time"
)

const (
	block  = 4096
	blocks = 16384 // 64 MB in total
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// /var/tmp is on the real disk; /tmp is often kept in RAM.
	file, err := os.CreateTemp("/var/tmp", "seek-*.dat")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.Write(bytes.Repeat([]byte("d"), block*blocks)); err != nil {
		return err
	}
	if err := file.Sync(); err != nil { // make sure it is really on disk
		return err
	}

	sequential := make([]int, blocks)
	for i := range sequential {
		sequential[i] = i
	}
	random := rand.Perm(blocks) // every block once, in shuffled order

	fmt.Printf("reading %d MB in %d blocks of 4 KB\n\n", block*blocks>>20, blocks)
	for _, test := range []struct {
		name  string
		order []int
	}{{"sequential", sequential}, {"random", random}} {
		took, err := read(file, test.order)
		if err != nil {
			return err
		}
		fmt.Printf("%-11s %v\n", test.name, took.Round(time.Millisecond))
	}
	return nil
}

// read times reading the blocks in the given order, starting with nothing cached.
func read(file *os.File, order []int) (time.Duration, error) {
	// Ask the kernel to drop this file from its page cache, so reads go to the disk.
	const dontNeed = 4
	_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, file.Fd(), 0, 0, dontNeed, 0, 0)
	if errno != 0 {
		return 0, errno
	}

	buffer := make([]byte, block)
	start := time.Now()
	for _, n := range order {
		// ReadAt reads one block from the given position in the file.
		if _, err := file.ReadAt(buffer, int64(n)*block); err != nil {
			return 0, err
		}
	}
	return time.Since(start), nil
}
