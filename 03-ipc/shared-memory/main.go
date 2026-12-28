// Shared memory: two processes map the same pages, so no data is copied between them.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"syscall"
)

const size = 4096 // one page

func main() {
	if len(os.Args) > 2 && os.Args[1] == "child" {
		child(os.Args[2])
		return
	}

	// /dev/shm is a filesystem that lives in RAM.
	file, err := os.CreateTemp("/dev/shm", "demo-*")
	check(err)
	defer os.Remove(file.Name())
	check(file.Truncate(size))

	// "memory" is a byte slice that points straight at the shared page.
	memory := mapFile(file)
	defer syscall.Munmap(memory)

	// An ordinary copy into the slice is enough to share the data.
	copy(memory, "hello from parent")
	fmt.Printf("parent PID=%d wrote: %q\n", os.Getpid(), text(memory))

	self, err := os.Executable()
	check(err)
	cmd := exec.Command(self, "child", file.Name())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	check(cmd.Run()) // waiting for the child keeps the two from writing at once

	fmt.Printf("parent PID=%d reads: %q\n", os.Getpid(), text(memory))
}

func child(path string) {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	check(err)
	memory := mapFile(file)
	defer syscall.Munmap(memory)

	fmt.Printf("child  PID=%d sees:  %q\n", os.Getpid(), text(memory))
	// Erase the old message before writing the reply.
	clear(memory)
	copy(memory, "reply from child")
}

// mapFile maps the file into this process's address space.
func mapFile(file *os.File) []byte {
	defer file.Close() // the mapping stays valid after the file is closed
	// MAP_SHARED means other processes mapping this file see our changes.
	memory, err := syscall.Mmap(int(file.Fd()), 0, size,
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	check(err)
	return memory
}

func text(memory []byte) string {
	// The message ends at the first zero byte.
	before, _, _ := bytes.Cut(memory, []byte{0})
	return string(before)
}

// check stops the program if an operation failed.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
