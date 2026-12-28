// Round Robin: each ready process gets a fixed time slice in turn.
package main

import (
	"fmt"
)

// Burst is the CPU time a job needs; Finish is filled in when it completes.
type Process struct {
	Name                     string
	Arrival, Burst, Priority int
	Finish                   int
}

// The same jobs are used by every algorithm, so the results can be compared.
func jobs() []*Process {
	return []*Process{
		{Name: "P1", Arrival: 0, Burst: 7, Priority: 3},
		{Name: "P2", Arrival: 2, Burst: 4, Priority: 1},
		{Name: "P3", Arrival: 4, Burst: 1, Priority: 4},
		{Name: "P4", Arrival: 5, Burst: 4, Priority: 2},
	}
}

const quantum = 2 // the time slice

func main() {
	processes := jobs() // listed in arrival order
	// How much CPU time each job still needs.
	remaining := map[*Process]int{}
	for _, p := range processes {
		remaining[p] = p.Burst
	}

	var queue []*Process
	arrived := 0
	// admit moves every job that has arrived by now into the ready queue.
	admit := func(clock int) {
		for arrived < len(processes) && processes[arrived].Arrival <= clock {
			queue = append(queue, processes[arrived])
			arrived++
		}
	}

	fmt.Printf("Round Robin timeline (quantum=%d)\n", quantum)
	clock, done := 0, 0
	admit(clock)
	for done < len(processes) {
		if len(queue) == 0 {
			clock++
			admit(clock)
			continue
		}
		// Take the job at the front of the queue.
		p := queue[0]
		queue = queue[1:]

		// Run for one time slice, or less if the job is nearly done.
		run := min(quantum, remaining[p])
		fmt.Printf("| %s %d-%d ", p.Name, clock, clock+run)
		clock += run
		remaining[p] -= run

		admit(clock) // new arrivals join ahead of the preempted process
		if remaining[p] > 0 {
			queue = append(queue, p) // back of the line
		} else {
			p.Finish = clock
			done++
		}
	}
	fmt.Print("|")
	report(processes)
}

// report prints waiting time (ready but not running) and turnaround time (arrival to finish).
func report(processes []*Process) {
	fmt.Println("\n\nprocess  arrival  burst  priority  waiting  turnaround")
	var waiting, turnaround int
	for _, p := range processes {
		// Turnaround is finish minus arrival; waiting is turnaround minus run time.
		t := p.Finish - p.Arrival
		w := t - p.Burst
		waiting, turnaround = waiting+w, turnaround+t
		fmt.Printf("%-7s  %7d  %5d  %8d  %7d  %10d\n", p.Name, p.Arrival, p.Burst, p.Priority, w, t)
	}
	n := float64(len(processes))
	fmt.Printf("\naverage waiting=%.2f  average turnaround=%.2f\n", float64(waiting)/n, float64(turnaround)/n)
}
