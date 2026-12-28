// Shortest Job First: of the ready processes, run the shortest one.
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

// better reports whether a should run before b.
func better(a, b *Process) bool {
	return a.Burst < b.Burst
}

func main() {
	processes := jobs()
	fmt.Println("SJF timeline")

	// "clock" is the simulated time; loop until every job is done.
	for clock, done := 0, 0; done < len(processes); {
		var next *Process
		for _, p := range processes {
			// Among jobs that have arrived and are unfinished, pick the one that has the shortest run time.
			if p.Finish == 0 && p.Arrival <= clock && (next == nil || better(p, next)) {
				next = p
			}
		}
		if next == nil {
			clock++ // nothing is ready: the CPU is idle
			continue
		}
		// Not preemptive: the chosen process runs to completion.
		fmt.Printf("| %s %d-%d ", next.Name, clock, clock+next.Burst)
		// Advance time to the moment this job finishes.
		clock += next.Burst
		next.Finish = clock
		done++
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
