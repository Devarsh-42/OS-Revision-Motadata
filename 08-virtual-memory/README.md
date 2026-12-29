# Virtual Memory

A process sees more memory than is really in use. Linux only for the first two programs.

The three replacement algorithms use the same 20 page requests and 3 frames:

| Algorithm | Page faults |
|---|---|
| FIFO | 15 |
| LRU | 12 |
| Optimal | 9 |

## Programs

- [x] [`demand-paging`](demand-paging): memory on first touch
- [x] [`mmap-file`](mmap-file): reading part of a huge file
- [x] [`lru-cache`](lru-cache): evicting the oldest use
- [x] [`fifo`](fifo): evict the oldest page
- [x] [`lru`](lru): evict the least recently used
- [x] [`optimal`](optimal): the best possible

## demand-paging

Asking for 64 MB uses no RAM. Each first write to a page faults, and the kernel then provides real memory. A second write does not fault.

**Used in real code:** Why a program's reserved memory is larger than the RAM it uses.

```sh
go run ./08-virtual-memory/demand-paging
```

```
start                    RAM in use:    2480 kB  new page faults: 10
after asking for 64 MB   RAM in use:    2536 kB  new page faults: 2
after first write        RAM in use:   68104 kB  new page faults: 16391
after second write       RAM in use:   68108 kB  new page faults: 6

64 MB is 16384 pages of 4096 bytes
```

## mmap-file

The 1 GB file is mapped into memory, but only the pages that are touched get loaded.

**Used in real code:** Databases and search indexes.

```sh
go run ./08-virtual-memory/mmap-file
```

```
file size:         1024 MB
read from middle:  "found me"
RAM used for this: about 48 kB
```

## lru-cache

A map finds items quickly and a linked list keeps them in order of use.

**Used in real code:** Redis, web caches and a common interview question.

```sh
go run ./08-virtual-memory/lru-cache
```

```
put user:1
put user:2
get user:1 -> "Asha" found=true
put user:3
  cache full, evicted user:2
get user:2 -> "" found=false
get user:1 -> "Asha" found=true
```

## fifo

Easy to implement, but it can evict a page that is still in heavy use.

**Used in real code:** The simplest replacement rule (simulation).

```sh
go run ./08-virtual-memory/fifo
```

```
page 7  FAULT  [7]
page 0  FAULT  [7 0]
page 1  FAULT  [7 0 1]
page 2  FAULT  [2 0 1]
page 0  hit    [2 0 1]
page 3  FAULT  [2 3 1]
page 0  FAULT  [2 3 0]
page 4  FAULT  [4 3 0]
page 2  FAULT  [4 2 0]
page 3  FAULT  [4 2 3]
page 0  FAULT  [0 2 3]
page 3  hit    [0 2 3]
page 2  hit    [0 2 3]
page 1  FAULT  [0 1 3]
page 2  FAULT  [0 1 2]
page 0  hit    [0 1 2]
page 1  hit    [0 1 2]
page 7  FAULT  [7 1 2]
page 0  FAULT  [7 0 2]
page 1  FAULT  [7 0 1]

FIFO: 15 page faults out of 20 requests
```

## lru

Uses the recent past to guess the near future.

**Used in real code:** The idea behind what operating systems and caches approximate (simulation).

```sh
go run ./08-virtual-memory/lru
```

```
page 7  FAULT  [7]
page 0  FAULT  [7 0]
page 1  FAULT  [7 0 1]
page 2  FAULT  [0 1 2]
page 0  hit    [1 2 0]
page 3  FAULT  [2 0 3]
page 0  hit    [2 3 0]
page 4  FAULT  [3 0 4]
page 2  FAULT  [0 4 2]
page 3  FAULT  [4 2 3]
page 0  FAULT  [2 3 0]
page 3  hit    [2 0 3]
page 2  hit    [0 3 2]
page 1  FAULT  [3 2 1]
page 2  hit    [3 1 2]
page 0  FAULT  [1 2 0]
page 1  hit    [2 0 1]
page 7  FAULT  [0 1 7]
page 0  hit    [1 7 0]
page 1  hit    [7 0 1]

LRU: 12 page faults out of 20 requests
```

## optimal

It needs to know future requests, so no real system can use it.

**Used in real code:** A benchmark for the other two (simulation).

```sh
go run ./08-virtual-memory/optimal
```

```
page 7  FAULT  [7]
page 0  FAULT  [7 0]
page 1  FAULT  [7 0 1]
page 2  FAULT  [2 0 1]
page 0  hit    [2 0 1]
page 3  FAULT  [2 0 3]
page 0  hit    [2 0 3]
page 4  FAULT  [2 4 3]
page 2  hit    [2 4 3]
page 3  hit    [2 4 3]
page 0  FAULT  [2 0 3]
page 3  hit    [2 0 3]
page 2  hit    [2 0 3]
page 1  FAULT  [2 0 1]
page 2  hit    [2 0 1]
page 0  hit    [2 0 1]
page 1  hit    [2 0 1]
page 7  FAULT  [7 0 1]
page 0  hit    [7 0 1]
page 1  hit    [7 0 1]

Optimal: 9 page faults out of 20 requests
```
