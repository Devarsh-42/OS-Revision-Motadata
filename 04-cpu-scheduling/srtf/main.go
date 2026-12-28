// Shortest Remaining Time First: SJF that can interrupt the running process.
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

func main() {
	processes := jobs()
	// How much CPU time each job still needs.
	remaining := map[*Process]int{}
	for _, p := range processes {
		remaining[p] = p.Burst
	}

	fmt.Println("SRTF timeline")
	var current *Process
	start := 0

	// Decide again at every tick, so a shorter new arrival takes over (preemption).
	for clock, done := 0, 0; done < len(processes); clock++ {
		var next *Process
		for _, p := range processes {
			// Pick the arrived job with the least time left.
			if p.Finish == 0 && p.Arrival <= clock && (next == nil || remaining[p] < remaining[next]) {
				next = p
			}
		}
		// A different job was chosen: print the slice that just ended.
		if next != current {
			if current != nil {
				fmt.Printf("| %s %d-%d ", current.Name, start, clock)
			}
			current, start = next, clock
		}
		if next == nil {
			continue
		}
		// Run the chosen job for one unit of time.
		remaining[next]--
		if remaining[next] == 0 {
			next.Finish = clock + 1
			done++
		}
	}
	fmt.Printf("| %s %d-%d |", current.Name, start, current.Finish)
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
