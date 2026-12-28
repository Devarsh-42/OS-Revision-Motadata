// Process groups: killing a parent leaves its children running; killing the group does not.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	// A shell that starts two background sleeps and waits for them.
	cmd := exec.Command("sh", "-c", "sleep 30 & sleep 30 & wait")
	// Put the child, and everything it starts, in a new process group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	pgid := cmd.Process.Pid // the group ID is the first member's PID
	time.Sleep(200 * time.Millisecond)
	show("started", pgid)

	// Kill sends SIGKILL to this one process only.
	if err := cmd.Process.Kill(); err != nil {
		log.Fatal(err)
	}
	cmd.Wait()
	show("killed parent only", pgid)

	// A negative PID means "every process in this group".
	if err := syscall.Kill(-pgid, syscall.SIGKILL); err != nil {
		log.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	show("killed the group", pgid)
}

// show lists the live processes of a group, found through /proc/<pid>/stat.
func show(when string, pgid int) {
	// Every running process has a numbered folder in /proc.
	entries, err := os.ReadDir("/proc")
	if err != nil {
		log.Fatal(err)
	}
	var members []string
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue // not a process
		}
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			continue // it has just exited
		}
		// Format: pid (name) state ppid pgrp ...
		text := string(data)
		// The name may contain spaces, so find the brackets around it first.
		open, end := strings.Index(text, "("), strings.LastIndex(text, ")")
		fields := strings.Fields(text[end+1:])
		// Keep live processes (not zombies) that belong to our group.
		if fields[0] != "Z" && fields[2] == strconv.Itoa(pgid) {
			members = append(members, fmt.Sprintf("%d(%s)", pid, text[open+1:end]))
		}
	}
	fmt.Printf("%-19s group %d has %d: %s\n", when+":", pgid, len(members), strings.Join(members, " "))
}
