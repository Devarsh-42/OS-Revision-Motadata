// Process creation and termination: create a child, wait for it, read its exit code.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
)

func main() {
	fmt.Printf("parent: PID=%d PPID=%d\n", os.Getpid(), os.Getppid())

	// Describe the program to run. Nothing is started yet.
	cmd := exec.Command("sh", "-c", "sleep 1; exit 3")
	// Start creates the child process and returns at once, without waiting.
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("parent: created child PID=%d\n", cmd.Process.Pid)

	fmt.Println("parent: waiting for the child to terminate...")
	// Wait pauses the parent until the child ends, then collects its result.
	err := cmd.Wait()

	// A non-zero exit status is reported as an ExitError; anything else is a real failure.
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		log.Fatal(err)
	}
	// ProcessState holds what the kernel reported about the finished child.
	fmt.Printf("parent: child %d exited with code %d\n", cmd.ProcessState.Pid(), cmd.ProcessState.ExitCode())
}
