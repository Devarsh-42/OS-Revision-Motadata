# Inter-Process Communication

How separate processes exchange data. Linux only.

Go channels are not listed: they connect goroutines inside one process, so they are not IPC.

PIDs, paths and ports in the sample outputs differ from run to run.

## Programs

- [x] [`pipes`](pipes): connecting commands
- [x] [`named-pipe`](named-pipe): a pipe with a file name
- [x] [`shared-memory`](shared-memory): mapping the same pages
- [x] [`sockets`](sockets): client and server

## pipes

Three processes are joined by two pipes. The parent closes its own copies of the pipe ends; otherwise the readers would wait forever for more input.

**Used in real code:** Shell commands such as `ps | grep`.

```sh
go run ./03-ipc/pipes
```

```
running: printf ... | sort | uniq -c
      2 apple
      1 banana
      1 cherry
```

## named-pipe

A FIFO appears in the filesystem (the `p` in its mode), so any process that knows the path can use it. Opening one end waits for the other.

**Used in real code:** Passing data between two unrelated programs.

```sh
go run ./03-ipc/named-pipe
```

```
reader PID=177271 created /tmp/fifo-611716464/messages (mode prw-------)
reader got: message 1 from writer PID=177283
reader got: message 2 from writer PID=177283
reader got: message 3 from writer PID=177283
```

## shared-memory

Parent and child map one file in `/dev/shm`. A write by one is visible to the other without copying. Here they take turns; concurrent writers would also need a lock.

**Used in real code:** Fast data sharing through `mmap`, as databases do.

```sh
go run ./03-ipc/shared-memory
```

```
parent PID=177289 wrote: "hello from parent"
child  PID=177307 sees:  "hello from parent"
parent PID=177289 reads: "reply from child"
```

## sockets

The same server code works over a Unix socket and over TCP. Only the network name and address change.

**Used in real code:** Docker (Unix socket), web APIs and databases (TCP).

```sh
go run ./03-ipc/sockets
```

```
server PID=177298 listening on unix /tmp/sock-3410705930/app.sock
client PID=177321 got reply: HELLO OVER UNIX
server PID=177298 listening on tcp 127.0.0.1:36699
client PID=177338 got reply: HELLO OVER TCP
```
