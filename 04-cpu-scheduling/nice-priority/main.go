// Nice values: on real Linux, a "nicer" process gets a smaller share of a busy CPU.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

const duration = 2 * time.Second

func main() {
	if len(os.Args) > 1 && os.Args[1] == "burn" {
		// The child does nothing but use the CPU until the time is up.
		for start := time.Now(); time.Since(start) < duration; {
		}
		return
	}

	fmt.Printf("two busy processes share CPU 0 for %v\n\n", duration)
	// Start both: nice 0 is normal priority, nice 19 is the lowest.
	normal, low := start("0"), start("19")

	a, b := cpuTime(normal), cpuTime(low)
	total := a + b
	fmt.Printf("nice  0: CPU time %-6v share %4.1f%%\n", a.Round(time.Millisecond), 100*float64(a)/float64(total))
	fmt.Printf("nice 19: CPU time %-6v share %4.1f%%\n", b.Round(time.Millisecond), 100*float64(b)/float64(total))
}

// start runs a busy loop with the given nice value, pinned to CPU 0.
func start(nice string) *exec.Cmd {
	self, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	// taskset picks the CPU and nice sets the priority, then our program runs.
	cmd := exec.Command("taskset", "-c", "0", "nice", "-n", nice, self, "burn")
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	return cmd
}

// cpuTime waits for the process and returns how long it actually ran.
func cpuTime(cmd *exec.Cmd) time.Duration {
	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
	// CPU time = time in our code plus time in the kernel on our behalf.
	return cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
}
