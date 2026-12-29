// Buffered I/O: collect small writes in memory to make far fewer system calls.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

const lines = 100_000

// counter counts how often the file is really written: one system call each time.
type counter struct {
	file  *os.File
	calls int
}

func (c *counter) Write(p []byte) (int, error) {
	c.calls++
	return c.file.Write(p)
}

func main() {
	fmt.Printf("writing %d log lines\n\n", lines)

	measure("unbuffered", func(out io.Writer) {
		write(out) // every line goes straight to the kernel
	})
	measure("buffered", func(out io.Writer) {
		buffer := bufio.NewWriter(out) // holds 4 KB before writing
		defer func() {
			// Without Flush, the last part of the data would be lost.
			check(buffer.Flush())
		}()
		write(buffer)
	})
}

func write(out io.Writer) {
	for i := range lines {
		_, err := fmt.Fprintf(out, "request %d handled\n", i)
		check(err)
	}
}

func measure(name string, run func(io.Writer)) {
	file, err := os.CreateTemp("", "log-*")
	check(err)
	defer os.Remove(file.Name())
	defer file.Close()

	out := &counter{file: file}
	start := time.Now()
	run(out)
	fmt.Printf("%-11s %6d system calls in %v\n", name, out.calls, time.Since(start).Round(time.Millisecond))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
