// Signals: the kernel notifies a process asynchronously.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// A channel on which Go delivers the signals that arrive.
	signals := make(chan os.Signal, 1)
	// SIGKILL and SIGSTOP are not listed: the kernel never lets a process catch them.
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	pid := os.Getpid()
	fmt.Printf("running as PID=%d\n", pid)
	fmt.Printf("press Ctrl+C, or run: kill -TERM %d\n", pid)

	// A ticker sends a value every second: our pretend work.
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		// select waits for whichever happens first: a signal or the next tick.
		select {
		// A signal arrived. Returning from main ends the program cleanly.
		case sig := <-signals:
			fmt.Printf("\ncaught signal %d (%v)\n", sig, sig)
			fmt.Println("cleaning up, then exiting")
			return
		case <-ticker.C:
			fmt.Println("working...")
		}
	}
}
