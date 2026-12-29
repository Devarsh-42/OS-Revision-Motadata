// Demand paging: the kernel gives real memory to a page only when it is first touched.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
)

const size = 64 << 20 // 64 MB

func main() {
	report("start", faults())

	// Ask for memory. This reserves addresses only.
	memory, err := syscall.Mmap(-1, 0, size,
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		log.Fatal(err)
	}
	defer syscall.Munmap(memory)
	// Use normal 4 KB pages (not huge pages), so that the faults can be counted.
	if err := syscall.Madvise(memory, syscall.MADV_NOHUGEPAGE); err != nil {
		log.Fatal(err)
	}
	report("after asking for 64 MB", faults())

	before := faults()
	touch(memory)
	report("after first write", before)

	before = faults()
	touch(memory)
	report("after second write", before)

	fmt.Printf("\n64 MB is %d pages of %d bytes\n", size/os.Getpagesize(), os.Getpagesize())
}

// touch writes one byte in every page.
func touch(memory []byte) {
	for i := 0; i < len(memory); i += os.Getpagesize() {
		memory[i] = 1
	}
}

// faults returns how many page faults this process has had without reading the disk.
func faults() int64 {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		log.Fatal(err)
	}
	return usage.Minflt
}

func report(step string, faultsBefore int64) {
	fmt.Printf("%-24s RAM in use: %7s kB  new page faults: %d\n", step, residentKB(), faults()-faultsBefore)
}

// residentKB reads VmRSS: the part of our memory that is really in RAM.
func residentKB() string {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		log.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			return strings.Fields(line)[1]
		}
	}
	return "?"
}
