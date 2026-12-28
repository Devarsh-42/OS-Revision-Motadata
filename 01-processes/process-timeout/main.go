// Timeouts: ask a slow child to stop (SIGTERM), then force it (SIGKILL).
package main

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

func main() {
	run("polite child", "exec sleep 10")
	run("stubborn child", `trap "" TERM; exec sleep 10`) // ignores SIGTERM
}

func run(name, script string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", script)
	// On timeout, send SIGTERM first. The default would be SIGKILL.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	// If the child is still alive this long afterwards, Go sends SIGKILL.
	cmd.WaitDelay = time.Second

	start := time.Now()
	err := cmd.Run()
	fmt.Printf("%-15s ended after %v: %v\n", name, time.Since(start).Round(time.Second), err)
}
