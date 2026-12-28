// Supervisor: restart a child that crashes, waiting longer each time.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

const maxAttempts = 5

func main() {
	if len(os.Args) > 2 && os.Args[1] == "worker" {
		worker(os.Args[2])
		return
	}

	self, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}

	backoff := 100 * time.Millisecond
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		cmd := exec.Command(self, "worker", strconv.Itoa(attempt))
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr

		err := cmd.Run()
		if err == nil {
			fmt.Println("supervisor: worker finished cleanly")
			return
		}
		fmt.Printf("supervisor: worker died (%v), restarting in %v\n", err, backoff)
		time.Sleep(backoff)
		backoff *= 2
	}
	log.Fatal("supervisor: giving up")
}

// worker fails in two different ways before it succeeds.
func worker(attempt string) {
	fmt.Printf("worker: PID=%d attempt %s\n", os.Getpid(), attempt)
	switch attempt {
	case "1":
		os.Exit(1) // an error exit
	case "2":
		syscall.Kill(os.Getpid(), syscall.SIGKILL) // like the out-of-memory killer
		select {}
	}
	fmt.Println("worker: job done")
}
