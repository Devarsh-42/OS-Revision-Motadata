# Threads

Linux only: the programs read `/proc` and use Linux system calls.

## Programs

- [x] [`thread-ids`](thread-ids): threads within one process
- [x] [`shared-memory`](shared-memory): what threads share
- [x] [`thread-states`](thread-states): scheduling and context switches
- [x] [`thread-pool`](thread-pool): reusing a fixed set of threads
- [x] [`cpu-vs-io`](cpu-vs-io): how many threads to run
- [x] [`parallel-speedup`](parallel-speedup): splitting a job across cores
- [x] [`graceful-stop`](graceful-stop): stopping workers cleanly
- [x] [`cpu-affinity`](cpu-affinity): pinning a thread to a CPU

Go has no direct API for creating threads. Each program starts a goroutine and
calls `runtime.LockOSThread()`, which gives it a kernel thread of its own.

PIDs, TIDs and addresses in the sample outputs differ from run to run.

## thread-ids

All threads report the same PID but different TIDs, and the kernel lists each one
in `/proc/self/task`.

```sh
go run ./02-threads/thread-ids
```

```
main: PID=138433
thread 4: PID=138433 TID=138433
thread 2: PID=138433 TID=138435
thread 1: PID=138433 TID=138437
thread 3: PID=138433 TID=138436

/proc/self/task has 9 threads: 138433 138434 138435 138436 138437 138438 138439 138440 138441
(the extra ones belong to the Go runtime)
```

## shared-memory

The global variable has one address and every thread's change to it is visible to
all. Each thread's local variable is at a different address, on its own stack.
Compare with [`parent-child`](../01-processes/parent-child), where nothing is shared.

```sh
go run ./02-threads/shared-memory
```

```
TID=139446  &shared=0x56c4a0 shared=101  &local=0xd340ebf6738 local=101
TID=139450  &shared=0x56c4a0 shared=102  &local=0xd340ebf5738 local=101
TID=139449  &shared=0x56c4a0 shared=103  &local=0xd340ebf5f38 local=101
main sees shared=103
```

## thread-states

One thread loops on the CPU and another keeps blocking in the kernel.

- **Voluntary** context switch: the thread gave up the CPU, for example to wait.
- **Non-voluntary** context switch: the scheduler preempted it.

```sh
go run ./02-threads/thread-states
taskset -c 0 go run ./02-threads/thread-states   # everything on one CPU
```

On one CPU the busy thread has to share, so it is preempted far more often:

```
busy thread (TID=138658)
  State:	R (running)
  voluntary_ctxt_switches:	30
  nonvoluntary_ctxt_switches:	1795
blocked thread (TID=138656)
  State:	S (sleeping)
  voluntary_ctxt_switches:	113
  nonvoluntary_ctxt_switches:	3
```

## thread-pool

Three threads serve ten jobs. An idle worker sleeps until a job arrives, and the
same TIDs are reused instead of creating a thread per job.

```sh
go run ./02-threads/thread-pool
```

```
worker 1 (TID=138633) started job 1
worker 3 (TID=138631) started job 3
worker 2 (TID=138634) started job 2
worker 2 (TID=138634) started job 4
worker 3 (TID=138631) started job 5
worker 1 (TID=138633) started job 6
worker 2 (TID=138634) started job 7
worker 1 (TID=138633) started job 8
worker 3 (TID=138631) started job 9
worker 1 (TID=138633) started job 10
10 jobs done by 3 threads
```

## cpu-vs-io

CPU-bound work stops improving once there is one thread per CPU. I/O-bound work keeps improving, because a blocked thread uses no CPU.

**Used in real code:** Sizing a worker pool.

```sh
go run ./02-threads/cpu-vs-io
```

```
16 CPUs, 64 tasks

threads     CPU-bound    I/O-bound
1              2.411s       3.211s
16              181ms        202ms
64              174ms         63ms
```

## parallel-speedup

The same primes are counted with more threads each time. The speedup can fall short of the number of CPUs, for example when two logical CPUs share one physical core.

**Used in real code:** Image, video and data processing.

```sh
go run ./02-threads/parallel-speedup
```

```
counting primes below 3000000 on 16 CPUs

threads=1   primes=216816  time=1.85s    speedup=1.0x
threads=2   primes=216816  time=913ms    speedup=2.0x
threads=4   primes=216816  time=442ms    speedup=4.2x
threads=16  primes=216816  time=216ms    speedup=8.6x
```

## graceful-stop

A thread is not killed from outside. It is asked to stop, checks between jobs and finishes the current one. Ctrl+C triggers the same path.

**Used in real code:** Cancelled requests and server shutdown.

```sh
go run ./02-threads/graceful-stop
```

```
main: stop requested (context deadline exceeded), waiting for workers
worker 2 (TID=156044): stopped after 4 jobs
worker 3 (TID=156046): stopped after 4 jobs
worker 1 (TID=156048): stopped after 4 jobs
main: all workers stopped
```

## cpu-affinity

Before pinning the scheduler may move the thread between CPUs. Afterwards it runs on one only.

**Used in real code:** Latency-sensitive work such as audio or trading.

```sh
go run ./02-threads/cpu-affinity
```

```
before pinning
  allowed:  0-15
  ran on:   7 7 7 2 2 2 2 2 2 2
pinned to CPU 15
  allowed:  15
  ran on:   15 15 15 15 15 15 15 15 15 15
```
