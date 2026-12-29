// Tail a file: print new lines as another process appends them, like "tail -f".
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"time"
)

const lines = 5

func main() {
	if len(os.Args) > 2 && os.Args[1] == "writer" {
		writer(os.Args[2])
		return
	}

	file, err := os.CreateTemp("", "app-*.log")
	check(err)
	defer os.Remove(file.Name())
	defer file.Close()

	// A second process plays the application that writes the log.
	self, err := os.Executable()
	check(err)
	cmd := exec.Command(self, "writer", file.Name())
	cmd.Stderr = os.Stderr
	check(cmd.Start())

	follow(file)
	check(cmd.Wait())
}

// follow reads to the end of the file, then waits for more.
func follow(file *os.File) {
	reader := bufio.NewReader(file)
	line := ""
	for seen := 0; seen < lines; {
		part, err := reader.ReadString('\n')
		line += part
		if errors.Is(err, io.EOF) {
			// End of file for now. The real tail asks the kernel to notify it (inotify).
			time.Sleep(50 * time.Millisecond)
			continue
		}
		check(err)
		fmt.Print("new line: ", line)
		line = ""
		seen++
	}
}

func writer(path string) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	check(err)
	defer file.Close()

	for i := 1; i <= lines; i++ {
		time.Sleep(200 * time.Millisecond)
		_, err := fmt.Fprintf(file, "%s request %d\n", time.Now().Format("15:04:05.000"), i)
		check(err)
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
