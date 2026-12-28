// Banker's algorithm: grant a request only if every process could still finish.
package main

import (
	"fmt"
	"slices"
)

type State struct {
	available  []int
	allocation [][]int // what each process holds
	need       [][]int // what each process may still ask for
}

// fits reports whether "want" is no more than "have" for every resource type.
func fits(want, have []int) bool {
	for r := range want {
		if want[r] > have[r] {
			return false
		}
	}
	return true
}

// safeSequence returns an order in which all processes can finish, if one exists.
func (s State) safeSequence() ([]int, bool) {
	// Simulate on a copy, so the real numbers are not changed.
	work := slices.Clone(s.available)
	finished := make([]bool, len(s.need))
	var order []int

	// Keep looking while at least one more process was able to finish.
	for progress := true; progress; {
		progress = false
		for p := range s.need {
			if !finished[p] && fits(s.need[p], work) {
				for r := range work {
					work[r] += s.allocation[p][r] // it finishes and returns everything
				}
				finished[p], progress = true, true
				order = append(order, p)
			}
		}
	}
	return order, len(order) == len(s.need)
}

// request grants the resources only if the resulting state is safe.
func (s *State) request(p int, want []int) {
	fmt.Printf("P%d requests %v: ", p, want)
	// Refuse more than the process declared, or more than is free.
	if !fits(want, s.need[p]) || !fits(want, s.available) {
		fmt.Println("denied, not available")
		return
	}
	// Pretend to grant it, then check whether the result is still safe.
	s.move(p, want, 1)
	if order, safe := s.safeSequence(); safe {
		fmt.Println("granted, safe order", order)
		return
	}
	s.move(p, want, -1) // undo
	fmt.Println("denied, it could lead to deadlock")
}

func (s *State) move(p int, amount []int, sign int) {
	for r := range amount {
		// sign is 1 to hand resources out and -1 to take them back.
		s.available[r] -= sign * amount[r]
		s.allocation[p][r] += sign * amount[r]
		s.need[p][r] -= sign * amount[r]
	}
}

func main() {
	s := State{
		available:  []int{3, 3, 2},
		allocation: [][]int{{0, 1, 0}, {2, 0, 0}, {3, 0, 2}, {2, 1, 1}, {0, 0, 2}},
		need:       [][]int{{7, 4, 3}, {1, 2, 2}, {6, 0, 0}, {0, 1, 1}, {4, 3, 1}},
	}

	order, safe := s.safeSequence()
	fmt.Printf("available %v, safe=%v, order %v\n\n", s.available, safe, order)

	s.request(1, []int{1, 0, 2})
	s.request(4, []int{3, 3, 0})
	s.request(0, []int{0, 2, 0})
}
