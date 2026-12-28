// Process states: a zombie (dead but not reaped) and an orphan (parent died first).
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 1 {
		// The same program plays three roles, chosen by its first argument.
		switch os.Args[1] {
		case "middle":
			middle()
		case "orphan":
			orphan()
		}
		return
	}
	zombie()
	runOrphan()
}

func zombie() {
	fmt.Println("--- zombie ---")
	// "true" is a tiny command that exits immediately.
	cmd := exec.Command("true")
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	pid := cmd.Process.Pid

	time.Sleep(200 * time.Millisecond) // the child exits, but we have not called Wait
	fmt.Printf("before Wait: child %d %s\n", pid, state(pid))

	if err := cmd.Wait(); err != nil { // reaping removes the process table entry
		log.Fatal(err)
	}
	fmt.Printf("after Wait:  child %d %s\n", pid, state(pid))
}

// state returns the State line from /proc/<pid>/status.
func state(pid int) string {
	// /proc/<pid>/status is the kernel's live report about a process.
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return "no longer exists"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "State:") {
			return strings.Join(strings.Fields(line), " ")
		}
	}
	return "state unknown"
}

// runOrphan starts "middle", which starts "orphan" and exits immediately.
func runOrphan() {
	fmt.Println("\n--- orphan ---")
	// Output returns only once the orphan has also closed the pipe.
	out, err := self("middle").Output()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(string(out))
}

func middle() {
	// Start the grandchild and pass it our PID, so it knows who its parent was.
	cmd := self("orphan", strconv.Itoa(os.Getpid()))
	cmd.Stdout = os.Stdout
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("parent %d: created child %d, exiting without waiting\n", os.Getpid(), cmd.Process.Pid)
}

func orphan() {
	parent, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	// Getppid returns the parent's PID. It changes once the parent has died.
	for os.Getppid() == parent {
		time.Sleep(10 * time.Millisecond)
	}
	ppid := os.Getppid()
	// /proc/<pid>/comm holds the name of a process.
	name, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", ppid))
	fmt.Printf("child %d: PPID changed %d -> %d (adopted by %s)\n",
		os.Getpid(), parent, ppid, strings.TrimSpace(string(name)))
}

// self builds a command that runs this same program with the given arguments.
func self(args ...string) *exec.Cmd {
	path, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	return exec.Command(path, args...)
}
