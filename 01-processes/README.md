# Processes

Linux only: the programs read `/proc` and use Linux system calls.

## Programs

- [x] [`create-process`](create-process): creation and termination
- [x] [`parent-child`](parent-child): separate address spaces
- [x] [`exec-command`](exec-command): replacing a process image
- [x] [`zombie-orphan`](zombie-orphan): process states and reaping
- [x] [`signals`](signals): asynchronous notification
- [x] [`process-timeout`](process-timeout): stopping a slow child
- [x] [`process-group`](process-group): killing a whole process tree
- [x] [`redirect-io`](redirect-io): redirecting stdin, stdout and stderr
- [x] [`supervisor`](supervisor): restarting a crashed child
- [x] [`resource-limits`](resource-limits): the open-file limit

Go's runtime is multithreaded, so it offers no plain `fork()`. `os/exec` creates a
process and loads a program into it in one step.

PIDs, TIDs and addresses in the sample outputs differ from run to run.

## create-process

A parent creates a child, waits for it to terminate and collects its exit code.

```sh
go run ./01-processes/create-process
```

```
parent: PID=138116 PPID=138013
parent: created child PID=138122
parent: waiting for the child to terminate...
parent: child 138122 exited with code 3
```

## parent-child

Both processes print the **same virtual address** with **different values**: each
process has its own address space. The child starts with fresh memory, so it never
sees the parent's `500`, and its `999` never reaches the parent.

```sh
go run ./01-processes/parent-child
```

```
parent PID=138187 PPID=138125  &balance=0x5c74b0  balance=500
child  PID=138193 PPID=138187  &balance=0x5c74b0  balance=100
child  PID=138193 PPID=138187  &balance=0x5c74b0  balance=999
parent PID=138187 PPID=138125  &balance=0x5c74b0  balance=500
```

## exec-command

Running `ls` creates a new process. `syscall.Exec` creates none: `ps` takes over
the current process, so the PID stays the same and the Go code never resumes.

```sh
go run ./01-processes/exec-command
```

```
ran ls in child PID=138282, read 479 bytes of its output
still running as PID=138276

PID=138276 is about to exec ps
    PID    PPID COMMAND
 138276  138199 ps
```

## zombie-orphan

A **zombie** has exited but its parent has not called `Wait`, so the kernel keeps
its process table entry. An **orphan** outlives its parent and is adopted by
another process (`init`, or a subreaper such as `systemd`).

```sh
go run ./01-processes/zombie-orphan
```

```
--- zombie ---
before Wait: child 138367 State: Z (zombie)
after Wait:  child 138367 no longer exists

--- orphan ---
parent 138368: created child 138374, exiting without waiting
child 138374: PPID changed 138368 -> 3796 (adopted by systemd)
```

## signals

The process catches `SIGINT` and `SIGTERM` and cleans up before exiting.
`SIGKILL` and `SIGSTOP` can never be caught.

```sh
go run ./01-processes/signals
```

From a second terminal, send the signal to the PID that the program prints (not
the PID of `go run`):

```sh
kill -TERM <pid>   # caught, cleans up
kill -KILL <pid>   # kills at once, no cleanup
```

```
running as PID=138772
press Ctrl+C, or run: kill -TERM 138772
working...
working...

caught signal 15 (terminated)
cleaning up, then exiting
```

## process-timeout

After one second the child gets `SIGTERM`, which lets it clean up. A child that ignores it gets `SIGKILL` one second later.

**Used in real code:** Stopping a hung external command such as `ffmpeg` or `git`.

```sh
go run ./01-processes/process-timeout
```

```
polite child    ended after 1s: signal: terminated
stubborn child  ended after 2s: signal: killed
```

## process-group

Killing only the parent leaves its children running. Signalling the negative group ID reaches every member.

**Used in real code:** Stopping a command together with everything it started.

```sh
go run ./01-processes/process-group
```

```
started:            group 155463 has 3: 155463(sh) 155464(sleep) 155465(sleep)
killed parent only: group 155463 has 2: 155464(sleep) 155465(sleep)
killed the group:   group 155463 has 0:
```

## redirect-io

A process reads from file descriptor 0 and writes to 1 and 2. The parent decides what they point to before the child starts: here fd 1 is a file, while fd 0 and 2 are pipes back to the parent.

**Used in real code:** Feeding input to a tool and writing its output to a log file.

```sh
go run ./01-processes/redirect-io
```

```
stderr (kept in memory):
sorting done

stdout (saved in /tmp/redirect-3794999043.log):
pipe:[669825]
/tmp/redirect-3794999043.log
pipe:[669826]
apple
banana
cherry
```

## supervisor

The worker fails twice, first with an error exit and then by `SIGKILL`. The supervisor restarts it and doubles the delay each time.

**Used in real code:** What `systemd`, Docker and PM2 do.

```sh
go run ./01-processes/supervisor
```

```
worker: PID=155567 attempt 1
supervisor: worker died (exit status 1), restarting in 100ms
worker: PID=155572 attempt 2
supervisor: worker died (signal: killed), restarting in 200ms
worker: PID=155577 attempt 3
worker: job done
supervisor: worker finished cleanly
```

## resource-limits

The program lowers its own limit, then opens files without closing them until the kernel refuses.

**Used in real code:** Diagnosing "too many open files" errors caused by descriptor leaks.

```sh
go run ./01-processes/resource-limits
```

```
open-file limit: soft=1048576 hard=1048576
soft limit lowered to 20
after 15 more files: open /dev/null: too many open files
after closing them, opening works again
```
