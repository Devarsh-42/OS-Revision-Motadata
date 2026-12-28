# CPU Scheduling

Which ready process runs next.

The first five programs are **simulations** over the same jobs, so their averages can be compared. Lower is better. Linux's own scheduler is more complex than any of them. `nice-priority` measures the real one.

| Algorithm | Average waiting | Average turnaround |
|---|---|---|
| FCFS | 4.75 | 8.75 |
| SJF | 4.00 | 8.00 |
| SRTF | 3.00 | 7.00 |
| Priority | 5.50 | 9.50 |
| Round Robin (quantum 2) | 5.00 | 9.00 |

## Programs

- [x] [`fcfs`](fcfs): First Come, First Served
- [x] [`sjf`](sjf): Shortest Job First
- [x] [`srtf`](srtf): Shortest Remaining Time First
- [x] [`priority`](priority): most urgent first
- [x] [`round-robin`](round-robin): equal time slices
- [x] [`nice-priority`](nice-priority): priority on real Linux

## fcfs

Jobs run in arrival order. Simple, but short jobs get stuck behind a long one (the convoy effect).

**Used in real code:** A basic job queue.

```sh
go run ./04-cpu-scheduling/fcfs
```

```
FCFS timeline
| P1 0-7 | P2 7-11 | P3 11-12 | P4 12-16 |

process  arrival  burst  priority  waiting  turnaround
P1             0      7         3        0           7
P2             2      4         1        5           9
P3             4      1         4        7           8
P4             5      4         2        7          11

average waiting=4.75  average turnaround=8.75
```

## sjf

Of the jobs that have arrived, the shortest runs next, to completion.

**Used in real code:** Batch systems where job length can be estimated.

```sh
go run ./04-cpu-scheduling/sjf
```

```
SJF timeline
| P1 0-7 | P3 7-8 | P2 8-12 | P4 12-16 |

process  arrival  burst  priority  waiting  turnaround
P1             0      7         3        0           7
P2             2      4         1        6          10
P3             4      1         4        3           4
P4             5      4         2        7          11

average waiting=4.00  average turnaround=8.00
```

## srtf

A newly arrived shorter job interrupts the running one. This gives the lowest average waiting time, but long jobs can starve.

**Used in real code:** The preemptive version of SJF.

```sh
go run ./04-cpu-scheduling/srtf
```

```
SRTF timeline
| P1 0-2 | P2 2-4 | P3 4-5 | P2 5-7 | P4 7-11 | P1 11-16 |

process  arrival  burst  priority  waiting  turnaround
P1             0      7         3        9          16
P2             2      4         1        1           5
P3             4      1         4        0           1
P4             5      4         2        2           6

average waiting=3.00  average turnaround=7.00
```

## priority

Lower number means higher priority. This version is not preemptive. Low-priority jobs can starve.

**Used in real code:** Urgent tasks ahead of background tasks.

```sh
go run ./04-cpu-scheduling/priority
```

```
Priority timeline
| P1 0-7 | P2 7-11 | P4 11-15 | P3 15-16 |

process  arrival  burst  priority  waiting  turnaround
P1             0      7         3        0           7
P2             2      4         1        5           9
P3             4      1         4       11          12
P4             5      4         2        6          10

average waiting=5.50  average turnaround=9.50
```

## round-robin

Each job runs for at most one quantum, then goes to the back of the queue, so every job gets a turn soon.

**Used in real code:** Time-sharing, and sharing work fairly between clients.

```sh
go run ./04-cpu-scheduling/round-robin
```

```
Round Robin timeline (quantum=2)
| P1 0-2 | P2 2-4 | P1 4-6 | P3 6-7 | P2 7-9 | P4 9-11 | P1 11-13 | P4 13-15 | P1 15-16 |

process  arrival  burst  priority  waiting  turnaround
P1             0      7         3        9          16
P2             2      4         1        3           7
P3             4      1         4        2           3
P4             5      4         2        6          10

average waiting=5.00  average turnaround=9.00
```

## nice-priority

Two busy processes are pinned to one CPU. The one with `nice` 19 gets a much smaller share. Needs `taskset` and `nice`.

**Used in real code:** Running backups or builds without slowing down a server.

```sh
go run ./04-cpu-scheduling/nice-priority
```

```
two busy processes share CPU 0 for 2s

nice  0: CPU time 1.971s share 94.4%
nice 19: CPU time 117ms  share  5.6%
```
