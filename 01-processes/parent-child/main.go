// Separate address spaces: a change made by the child is invisible to the parent.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

var balance = 100

func main() {
	if len(os.Args) > 1 && os.Args[1] == "child" {
		child()
		return
	}

	balance = 500
	report("parent")

	// Run this same program again as a child process.
	self, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command(self, "child")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}

	report("parent")
}

func child() {
	// The child has its own memory, so it does not see the parent's 500.
	report("child")
	balance = 999
	report("child")
}

// report prints the same virtual address in both processes, with different values.
func report(who string) {
	fmt.Printf("%-6s PID=%d PPID=%d  &balance=%p  balance=%d\n",
		who, os.Getpid(), os.Getppid(), &balance, balance)
}
