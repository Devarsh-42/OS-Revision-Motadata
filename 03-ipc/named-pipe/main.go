// Named pipe (FIFO): processes that share only a file path can exchange data.
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func main() {
	if len(os.Args) > 2 && os.Args[1] == "writer" {
		writer(os.Args[2])
		return
	}

	// Make a private temporary folder, removed when main ends.
	dir, err := os.MkdirTemp("", "fifo-*")
	check(err)
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "messages")
	// Create the named pipe. 0o600 means only our user may read or write it.
	check(syscall.Mkfifo(path, 0o600))

	info, err := os.Stat(path)
	check(err)
	fmt.Printf("reader PID=%d created %s (mode %v)\n", os.Getpid(), path, info.Mode())

	self, err := os.Executable()
	check(err)
	// Start a second process and give it only the path of the pipe.
	cmd := exec.Command(self, "writer", path)
	cmd.Stderr = os.Stderr
	check(cmd.Start())

	// Opening blocks until the other end is opened too.
	fifo, err := os.Open(path)
	check(err)
	defer fifo.Close()

	// A scanner reads the pipe one line at a time.
	lines := bufio.NewScanner(fifo)
	for lines.Scan() { // ends when the writer closes the pipe
		fmt.Println("reader got:", lines.Text())
	}
	check(lines.Err())
	check(cmd.Wait())
}

func writer(path string) {
	// Open the same pipe for writing only.
	fifo, err := os.OpenFile(path, os.O_WRONLY, 0)
	check(err)
	defer fifo.Close()

	for i := 1; i <= 3; i++ {
		// Writing to the pipe sends the text to the reader.
		_, err := fmt.Fprintf(fifo, "message %d from writer PID=%d\n", i, os.Getpid())
		check(err)
	}
}

// check stops the program if an operation failed.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
