# OS-Revision-Motadata

Topic-wise Operating System programs written in Go.

## Topics

| # | Topic |
|---|-------|
| 01 | [Processes](01-processes) |
| 02 | [Threads](02-threads) |
| 03 | [Inter-Process Communication](03-ipc) |
| 04 | [CPU Scheduling](04-cpu-scheduling) |
| 05 | [Synchronization](05-synchronization) |
| 06 | [Deadlocks](06-deadlocks) |
| 07 | [Memory Management](07-memory-management) |
| 08 | [Virtual Memory](08-virtual-memory) |
| 09 | [File Systems](09-file-systems) |
| 10 | [Disk Scheduling](10-disk-scheduling) |

## Layout

Each program gets its own folder with a `main.go`:

```
04-cpu-scheduling/
├── README.md
└── fcfs/
    └── main.go
```

## Run

```sh
go run ./04-cpu-scheduling/fcfs
go run -race ./05-synchronization/race-condition   # detect data races
```
