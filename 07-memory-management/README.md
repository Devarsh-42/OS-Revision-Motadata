# Memory Management

Where data lives and how memory is handed out. Timings and memory figures differ between runs and machines.

The three allocation programs use the same free blocks and requests:

| Strategy | Requests placed |
|---|---|
| First fit | 3 of 4 |
| Best fit | 4 of 4 |
| Worst fit | 3 of 4 |

This is one example; best fit does not win for every workload.

## Programs

- [x] [`stack-vs-heap`](stack-vs-heap): what allocation costs
- [x] [`memory-leak`](memory-leak): memory that is never freed
- [x] [`object-pool`](object-pool): reusing buffers
- [x] [`cache-locality`](cache-locality): access order matters
- [x] [`first-fit`](first-fit): first block that fits
- [x] [`best-fit`](best-fit): tightest block
- [x] [`worst-fit`](worst-fit): largest block
- [x] [`paging`](paging): address translation

## stack-vs-heap

A returned value can stay on the stack. A returned pointer must outlive the function, so it goes on the heap. See the compiler's decisions with `go build -gcflags=-m ./07-memory-management/stack-vs-heap`.

**Used in real code:** Reducing garbage collection work in hot code.

```sh
go run ./07-memory-management/stack-vs-heap
```

```
return a value:   0 heap allocations per call
return a pointer: 1 heap allocations per call

every heap allocation is later work for the garbage collector
```

## memory-leak

A small slice still points into its large array, so the whole array stays alive. Copying the part you need releases it.

**Used in real code:** Servers whose memory keeps growing.

```sh
go run ./07-memory-management/memory-leak
```

```
100 requests of 1 MB, keeping 16 bytes of each

slicing: 100 MB still in use
copying:   0 MB still in use
```

## object-pool

`sync.Pool` hands back a used buffer instead of allocating a new one, so there is far less to collect.

**Used in real code:** JSON encoding and request handling in busy servers.

```sh
go run ./07-memory-management/object-pool
```

```
20000 requests, each needing a 32 KB buffer

new buffer     allocated  625 MB, garbage collections: 212
pooled buffer  allocated    0 MB, garbage collections: 0
```

## cache-locality

Both loops do the same additions. Reading neighbouring memory is faster because the CPU loads and prefetches it in blocks.

**Used in real code:** Image processing, matrices and large arrays.

```sh
go run ./07-memory-management/cache-locality
```

```
row by row:       sum=16777216 in 43ms
column by column: sum=16777216 in 440ms
```

## first-fit

Fast, because the search stops at the first block that is large enough.

**Used in real code:** Memory allocators (simulation).

```sh
go run ./07-memory-management/first-fit
```

```
First fit, free blocks [100 500 200 300 600]
212 KB: block 1 (500 KB), 288 KB left
417 KB: block 4 (600 KB), 183 KB left
112 KB: block 1 (288 KB), 176 KB left
426 KB: FAILED, no single block is big enough
free blocks now [100 176 200 300 183] total 959 KB
```

## best-fit

Leaves the smallest remainder, but has to check every block.

**Used in real code:** Memory allocators (simulation).

```sh
go run ./07-memory-management/best-fit
```

```
Best fit, free blocks [100 500 200 300 600]
212 KB: block 3 (300 KB), 88 KB left
417 KB: block 1 (500 KB), 83 KB left
112 KB: block 2 (200 KB), 88 KB left
426 KB: block 4 (600 KB), 174 KB left
free blocks now [100 83 88 88 174] total 533 KB
```

## worst-fit

Leaves the largest remainder, but uses up the big blocks early.

**Used in real code:** Memory allocators (simulation).

```sh
go run ./07-memory-management/worst-fit
```

```
Worst fit, free blocks [100 500 200 300 600]
212 KB: block 4 (600 KB), 388 KB left
417 KB: block 1 (500 KB), 83 KB left
112 KB: block 4 (388 KB), 276 KB left
426 KB: FAILED, no single block is big enough
free blocks now [100 83 200 300 276] total 959 KB
```

## paging

The page number is looked up in the page table and the offset is kept. An unmapped page causes a page fault.

**Used in real code:** What the CPU does on every memory access (simulation).

```sh
go run ./07-memory-management/paging
```

```
this machine's page size: 4096 bytes
page table (page -> frame): map[0:5 1:2 2:7]

virtual 0x000042: page 0, offset   66 -> frame 5, physical 0x005042
virtual 0x001abc: page 1, offset 2748 -> frame 2, physical 0x002abc
virtual 0x002fff: page 2, offset 4095 -> frame 7, physical 0x007fff
virtual 0x005000: page 5 not mapped -> PAGE FAULT
```
