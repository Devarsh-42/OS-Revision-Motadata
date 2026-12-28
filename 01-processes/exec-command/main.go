// Creating a new process versus replacing the current one (exec).
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func main() {
	// 1. New process: ls runs in a child and we get control back.
	cmd := exec.Command("ls", "/proc/self")
	// Output runs the child and returns everything it printed.
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ran ls in child PID=%d, read %d bytes of its output\n", cmd.ProcessState.Pid(), len(out))
	fmt.Printf("still running as PID=%d\n\n", os.Getpid())

	// 2. Replace this process: ps takes over, keeping the same PID.
	path, err := exec.LookPath("ps")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PID=%d is about to exec ps\n", os.Getpid())
	// By convention the first argument is the program's own name.
	args := []string{"ps", "-o", "pid,ppid,comm", "-p", strconv.Itoa(os.Getpid())}
	// Load ps into this process. Our Go code is replaced and stops existing.
	err = syscall.Exec(path, args, os.Environ())

	// Reached only if exec failed, because a successful exec never returns.
	log.Fatal(err)
}
