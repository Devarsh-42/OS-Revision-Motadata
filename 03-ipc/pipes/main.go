// Pipes: the output of one process becomes the input of the next, as in a shell.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

func main() {
	fmt.Println(`running: printf ... | sort | uniq -c`)

	// Three commands, like the three parts of a shell pipeline.
	producer := exec.Command("printf", `banana\napple\ncherry\napple\n`)
	sorter := exec.Command("sort")
	counter := exec.Command("uniq", "-c")

	// A pipe is a kernel buffer with a read end and a write end.
	r1, w1 := pipe()
	r2, w2 := pipe()
	// Connect them: producer -> pipe 1 -> sort -> pipe 2 -> uniq -> terminal.
	producer.Stdout = w1
	sorter.Stdin, sorter.Stdout = r1, w2
	counter.Stdin, counter.Stdout = r2, os.Stdout

	cmds := []*exec.Cmd{producer, sorter, counter}
	for _, c := range cmds {
		// Start all three; they run at the same time.
		if err := c.Start(); err != nil {
			log.Fatal(err)
		}
	}
	// The parent must close its copies, or the readers never see end-of-file.
	for _, f := range []*os.File{r1, w1, r2, w2} {
		f.Close()
	}
	for _, c := range cmds {
		// Wait for each command to finish.
		if err := c.Wait(); err != nil {
			log.Fatal(err)
		}
	}
}

func pipe() (*os.File, *os.File) {
	// Ask the kernel for a new pipe: r is for reading, w is for writing.
	r, w, err := os.Pipe()
	if err != nil {
		log.Fatal(err)
	}
	return r, w
}
