// Producer-consumer: a bounded job queue built from a mutex and condition variables.
package main

import (
	"fmt"
	"sync"
	"time"
)

const capacity = 2

// The queue, its lock, and two conditions that goroutines can sleep on.
type Queue struct {
	mu                sync.Mutex
	notFull, notEmpty *sync.Cond
	jobs              []int
}

func NewQueue() *Queue {
	q := &Queue{}
	// Both conditions use the same lock as the queue.
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Put(job int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	// Check in a loop: the queue may have changed again by the time we wake.
	for len(q.jobs) == capacity {
		fmt.Printf("queue full: producer waits to add job %d\n", job)
		q.notFull.Wait() // releases the lock while asleep
	}
	q.jobs = append(q.jobs, job)
	fmt.Printf("produced job %d  queue=%v\n", job, q.jobs)
	// Wake a consumer: there is something to take.
	q.notEmpty.Signal()
}

func (q *Queue) Get() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	// Sleep while there is nothing to take.
	for len(q.jobs) == 0 {
		q.notEmpty.Wait()
	}
	// Remove the oldest job from the front.
	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	fmt.Printf("consumed job %d  queue=%v\n", job, q.jobs)
	// Wake a producer: there is room again.
	q.notFull.Signal()
	return job
}

func main() {
	q := NewQueue()
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup

	wg.Go(func() { // fast producer
		for job := 1; job <= 6; job++ {
			q.Put(job)
		}
	})
	wg.Go(func() { // slow consumer
		for range 6 {
			time.Sleep(50 * time.Millisecond)
			q.Get()
		}
	})
	wg.Wait()
}
