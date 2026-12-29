# Disk Scheduling

The order in which disk requests are served.

The first five programs are **simulations** of a moving disk head over the same requests. Lower is better:

| Algorithm | Head movement (tracks) |
|---|---|
| FCFS | 640 |
| SSTF | 236 |
| LOOK | 299 |
| SCAN | 331 |
| C-SCAN | 382 |

These matter for spinning disks. SSDs have no moving head, but access order still matters, as `sequential-vs-random` shows.

## Programs

- [x] [`fcfs`](fcfs): arrival order
- [x] [`sstf`](sstf): nearest request first
- [x] [`scan`](scan): the elevator
- [x] [`c-scan`](c-scan): one direction only
- [x] [`look`](look): turn at the last request
- [x] [`sequential-vs-random`](sequential-vs-random): measured on your disk

## fcfs

Fair, but the head swings back and forth.

**Used in real code:** A baseline for comparison.

```sh
go run ./10-disk-scheduling/fcfs
```

```
FCFS: head starts at 53
path: [98 183 37 122 14 124 65 67]
total head movement: 640 tracks
```

## sstf

Little movement, but far-away requests can starve.

**Used in real code:** Cutting seek time.

```sh
go run ./10-disk-scheduling/sstf
```

```
SSTF: head starts at 53
path: [65 67 37 14 98 122 124 183]
total head movement: 236 tracks
```

## scan

The head sweeps to one end of the disk, then returns, so nothing starves.

**Used in real code:** The idea behind classic disk schedulers.

```sh
go run ./10-disk-scheduling/scan
```

```
SCAN: head starts at 53
path: [65 67 98 122 124 183 199 37 14]
total head movement: 331 tracks
```

## c-scan

Serves upwards only, then jumps back to track 0. The jump is counted here.

**Used in real code:** More even waiting times than SCAN.

```sh
go run ./10-disk-scheduling/c-scan
```

```
C-SCAN: head starts at 53
path: [65 67 98 122 124 183 199 0 14 37]
total head movement: 382 tracks
```

## look

The same sweep as SCAN without travelling to the edge of the disk.

**Used in real code:** A practical improvement on SCAN.

```sh
go run ./10-disk-scheduling/look
```

```
LOOK: head starts at 53
path: [65 67 98 122 124 183 37 14]
total head movement: 299 tracks
```

## sequential-vs-random

Reading in order lets the kernel fetch ahead. The page cache is dropped first, so the reads reach the disk. Needs a real disk at `/var/tmp`.

**Used in real code:** Why databases append to logs and read in order.

```sh
go run ./10-disk-scheduling/sequential-vs-random
```

```
reading 64 MB in 16384 blocks of 4 KB

sequential  51ms
random      846ms
```
