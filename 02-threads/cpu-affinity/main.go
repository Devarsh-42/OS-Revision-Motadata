// CPU affinity: restrict a thread to one CPU.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// cpuSet is a bit mask with one bit per CPU, room for 1024 CPUs.
type cpuSet [16]uint64

func main() {
	runtime.LockOSThread() // affinity belongs to a thread, so stay on this one

	// Read which CPUs the kernel currently lets this thread use.
	var allowed cpuSet
	affinity(syscall.SYS_SCHED_GETAFFINITY, &allowed)
	report("before pinning")

	// Pick the highest-numbered CPU that we are allowed to use.
	target := -1
	for cpu := range len(allowed) * 64 {
		// Test whether the bit for this CPU is set.
		if allowed[cpu/64]&(1<<(cpu%64)) != 0 {
			target = cpu
		}
	}
	var one cpuSet
	// Build a mask with only the chosen CPU's bit set, then apply it.
	one[target/64] = 1 << (target % 64)
	affinity(syscall.SYS_SCHED_SETAFFINITY, &one)
	report(fmt.Sprintf("pinned to CPU %d", target))
}

// affinity gets or sets the CPU mask of the calling thread (thread ID 0).
func affinity(call uintptr, set *cpuSet) {
	// Call the kernel directly: Go has no ready-made function for this.
	_, _, errno := syscall.RawSyscall(call, 0, unsafe.Sizeof(*set), uintptr(unsafe.Pointer(set)))
	if errno != 0 {
		log.Fatal(errno)
	}
}

// report prints the allowed CPUs and the CPUs the thread actually ran on.
func report(when string) {
	var ran []string
	for range 10 {
		time.Sleep(10 * time.Millisecond)
		// /proc/thread-self describes the thread that is reading it.
		data, err := os.ReadFile("/proc/thread-self/stat")
		if err != nil {
			log.Fatal(err)
		}
		// The CPU last used is field 39; fields after the name start at field 3.
		text := string(data)
		ran = append(ran, strings.Fields(text[strings.LastIndex(text, ")")+1:])[36])
	}

	status, err := os.ReadFile("/proc/thread-self/status")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(when)
	for _, line := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(line, "Cpus_allowed_list:") {
			fmt.Println("  allowed: ", strings.Fields(line)[1])
		}
	}
	fmt.Println("  ran on:  ", strings.Join(ran, " "))
}
