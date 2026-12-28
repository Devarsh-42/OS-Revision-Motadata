# Synchronization

Sharing data safely. Goroutines stand in for concurrent requests; the runtime runs them on several threads.

Exact numbers and ordering in the sample outputs can differ from run to run.

## Programs

- [x] [`race-condition`](race-condition): a lost update
- [x] [`mutex`](mutex): fixing the race
- [x] [`atomic`](atomic): lock-free counters
- [x] [`semaphore`](semaphore): at most N at once
- [x] [`producer-consumer`](producer-consumer): a bounded queue
- [x] [`readers-writers`](readers-writers): shared and exclusive locks
- [x] [`file-lock`](file-lock): one copy of a job

## race-condition

Both read the same value and both write it back plus one, so one deposit disappears. Go can detect this: `go run -race ./05-synchronization/race-condition`.

**Used in real code:** Two requests updating one bank balance.

```sh
go run ./05-synchronization/race-condition
```

```
1000 deposits of 1
expected balance: 1000
actual balance:   159
```

## mutex

The same read and write, but only one goroutine at a time may be between `Lock` and `Unlock`.

**Used in real code:** Protecting any shared state.

```sh
go run ./05-synchronization/mutex
```

```
1000 deposits of 1
expected balance: 1000
actual balance:   1000
```

## atomic

An atomic add cannot be interrupted halfway. Use it for single values; use a mutex when several steps must happen together.

**Used in real code:** Request counters and metrics.

```sh
go run ./05-synchronization/atomic
```

```
requests handled: 1000000
plain counter:    202628
atomic counter:   1000000
```

## semaphore

Three slots are shared by nine requests. The rest wait until a slot is released.

**Used in real code:** Limiting concurrent database or API connections.

```sh
go run ./05-synchronization/semaphore
```

```
  0ms  request 9 connected (1/3 in use)
  0ms  request 3 connected (2/3 in use)
  0ms  request 1 connected (3/3 in use)
100ms  request 6 connected (3/3 in use)
100ms  request 4 connected (3/3 in use)
100ms  request 2 connected (3/3 in use)
201ms  request 5 connected (3/3 in use)
201ms  request 7 connected (3/3 in use)
201ms  request 8 connected (3/3 in use)
```

## producer-consumer

The producer sleeps when the queue is full, and the consumer sleeps when it is empty. This shows the mechanism; in everyday Go a buffered channel does the same job.

**Used in real code:** Background job queues.

```sh
go run ./05-synchronization/producer-consumer
```

```
produced job 1  queue=[1]
produced job 2  queue=[1 2]
queue full: producer waits to add job 3
consumed job 1  queue=[2]
produced job 3  queue=[2 3]
queue full: producer waits to add job 4
consumed job 2  queue=[3]
produced job 4  queue=[3 4]
queue full: producer waits to add job 5
consumed job 3  queue=[4]
produced job 5  queue=[4 5]
queue full: producer waits to add job 6
consumed job 4  queue=[5]
produced job 6  queue=[5 6]
consumed job 5  queue=[6]
consumed job 6  queue=[]
```

## readers-writers

Readers hold the lock together. The writer waits for them to finish, and new readers wait for the writer.

**Used in real code:** A cache that is read often and updated rarely.

```sh
go run ./05-synchronization/readers-writers
```

```
5 reads with Mutex:   500ms
5 reads with RWMutex: 100ms

  0ms  reader 1 reading
100ms  reader 1 read "old price" and finished
100ms  writer updating
201ms  reader 2 read "new price"
```

## file-lock

A mutex works inside one process only. `flock` is held by the kernel, so it works between processes and is released if the holder crashes.

**Used in real code:** Stopping two copies of a cron job from running at once.

```sh
go run ./05-synchronization/file-lock
```

```
PID=177381 took the lock, starting a second copy
PID=177400: job is already running, exiting
PID=177381 released the lock, starting another copy
PID=177418: got the lock, running the job
```
