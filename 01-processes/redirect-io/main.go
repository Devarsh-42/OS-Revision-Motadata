// Redirection: decide where a child's stdin, stdout and stderr go.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

func main() {
	// Create an empty temporary file to receive the child's output.
	logFile, err := os.CreateTemp("", "redirect-*.log")
	if err != nil {
		log.Fatal(err)
	}
	// defer runs these when main ends: close the file, then delete it.
	defer os.Remove(logFile.Name())
	defer logFile.Close()

	// A buffer in memory to receive the child's error messages.
	var errOutput bytes.Buffer

	// The script shows where its fd 0, 1 and 2 point, sorts stdin, then reports on stderr.
	script := "readlink /proc/$$/fd/0 /proc/$$/fd/1 /proc/$$/fd/2; sort; echo 'sorting done' >&2"
	cmd := exec.Command("sh", "-c", script)
	cmd.Stdin = strings.NewReader("cherry\napple\nbanana\n") // fd 0: from a string
	cmd.Stdout = logFile                                     // fd 1: into a file
	cmd.Stderr = &errOutput                                  // fd 2: into memory
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}

	// Read back what the child wrote into the file.
	saved, err := os.ReadFile(logFile.Name())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("stderr (kept in memory):\n%s\n", errOutput.String())
	fmt.Printf("stdout (saved in %s):\n%s", logFile.Name(), saved)
}
