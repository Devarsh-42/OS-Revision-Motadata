# Deadlocks

A deadlock is a circle of waiting: each side holds something the next one needs.

It needs all four of: **mutual exclusion**, **hold and wait**, **no preemption** and **circular wait**. Breaking any one prevents it.

Ordering and timings in the sample outputs can differ from run to run.

## Programs

- [x] [`deadlock-demo`](deadlock-demo): making it happen
- [x] [`lock-ordering`](lock-ordering): prevention
- [x] [`lock-timeout`](lock-timeout): recovery by retrying
- [x] [`deadlock-detection`](deadlock-detection): finding a cycle
- [x] [`dining-philosophers`](dining-philosophers): a classic problem
- [x] [`bankers-algorithm`](bankers-algorithm): avoidance

## deadlock-demo

Each transfer locks its first account, then waits for the other. The program gives up after one second so that it can exit.

**Used in real code:** Two money transfers between the same accounts.

```sh
go run ./06-deadlocks/deadlock-demo
```

```
transfer A->B: locked A
transfer B->A: locked B
transfer B->A: waiting for A
transfer A->B: waiting for B

DEADLOCK: each transfer holds the lock the other one needs
```

## lock-ordering

Every transfer locks the lower account ID first, which rules out circular wait.

**Used in real code:** The usual fix in application code.

```sh
go run ./06-deadlocks/lock-ordering
```

```
2000 transfers in both directions finished without deadlock
A=8000 B=12000 total=20000
```

## lock-timeout

A side that cannot get its second lock releases the first, which breaks hold and wait. A random pause avoids livelock.

**Used in real code:** Lock and request timeouts in databases and services.

```sh
go run ./06-deadlocks/lock-timeout
```

```
transfer B->A: done on attempt 1
transfer A->B: timed out, released its lock, retrying in 191ms
transfer A->B: done on attempt 2
```

## deadlock-detection

A cycle in the wait-for graph is a deadlock. Cancelling one member of the cycle frees the others.

**Used in real code:** Databases cancel one transaction and report a deadlock error.

```sh
go run ./06-deadlocks/deadlock-detection
```

```
T1 waits for T2
T2 waits for T3
T3 waits for T1
T4 waits for T1

deadlock among transactions [1 2 3]
cancelling T3
no deadlock left
```

## dining-philosophers

Five philosophers share five forks. Picking up the lower-numbered fork first prevents the deadlock.

**Used in real code:** Interview questions about lock ordering.

```sh
go run ./06-deadlocks/dining-philosophers
```

```
philosopher 0 ate 3 times
philosopher 1 ate 3 times
philosopher 2 ate 3 times
philosopher 3 ate 3 times
philosopher 4 ate 3 times
```

## bankers-algorithm

A request is granted only if some order still lets every process finish.

**Used in real code:** Mostly theory, for exams and interviews.

```sh
go run ./06-deadlocks/bankers-algorithm
```

```
available [3 3 2], safe=true, order [1 3 4 0 2]

P1 requests [1 0 2]: granted, safe order [1 3 4 0 2]
P4 requests [3 3 0]: denied, not available
P0 requests [0 2 0]: denied, it could lead to deadlock
```
