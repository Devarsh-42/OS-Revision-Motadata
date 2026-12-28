// File lock: allow only one running copy of a job, even across separate processes.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "job" {
		job()
		return
	}

	// The first copy tries to take the lock.
	lock, ok := tryLock()
	if !ok {
		fmt.Println("another copy is already running")
		return
	}
	fmt.Printf("PID=%d took the lock, starting a second copy\n", os.Getpid())
	runCopy()

	lock.Close() // closing the file releases the lock, and so does exiting or crashing
	fmt.Printf("PID=%d released the lock, starting another copy\n", os.Getpid())
	runCopy()
}

func job() {
	lock, ok := tryLock()
	if !ok {
		fmt.Printf("PID=%d: job is already running, exiting\n", os.Getpid())
		return
	}
	defer lock.Close()
	fmt.Printf("PID=%d: got the lock, running the job\n", os.Getpid())
}

// tryLock asks the kernel for an exclusive lock without waiting for it.
func tryLock() (*os.File, bool) {
	// Every copy uses the same file, which is how they find each other.
	path := filepath.Join(os.TempDir(), "os-basics-job.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		log.Fatal(err)
	}
	// LOCK_EX means only one holder; LOCK_NB means fail at once instead of waiting.
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	// EWOULDBLOCK means another process already holds the lock.
	if errors.Is(err, syscall.EWOULDBLOCK) {
		file.Close()
		return nil, false
	}
	if err != nil {
		log.Fatal(err)
	}
	return file, true
}

func runCopy() {
	self, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command(self, "job")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
