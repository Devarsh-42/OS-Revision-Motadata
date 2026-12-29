# File Systems

Storing data safely. Linux only.

Inode numbers, times and speeds in the sample outputs differ from run to run.

## Programs

- [x] [`file-operations`](file-operations): create, read, update, delete
- [x] [`directory-walk`](directory-walk): visiting a folder tree
- [x] [`file-permissions`](file-permissions): read, write and execute bits
- [x] [`buffered-io`](buffered-io): fewer system calls
- [x] [`atomic-write`](atomic-write): no half-written files
- [x] [`inodes-links`](inodes-links): names versus data
- [x] [`tail-file`](tail-file): following a log

## file-operations

The basic life of a file, with every error checked, including the one from `Close`.

**Used in real code:** Almost every program.

```sh
go run ./09-file-systems/file-operations
```

```
created notes.txt
appended a line
contents:
first line
second line
size: 23 bytes
renamed to archive.txt
deleted, exists now? false
```

## directory-walk

`filepath.WalkDir` visits every entry. Returning `fs.SkipDir` leaves out a folder such as `.git`.

**Used in real code:** Search tools, backups and build tools.

```sh
go run ./09-file-systems/directory-walk
```

```
skip  .git/
file  docs/readme.md
go    main.go
go    pkg/db/db.go

3 files, 87 bytes
```

## file-permissions

Each file has permissions for owner, group and others. The umask removes some of them from new files.

**Used in real code:** Fixing "permission denied" and protecting secrets.

```sh
go run ./09-file-systems/file-permissions
```

```
asked for 0666, umask 022  -rw-r--r-- (0644)
secret file                -rw------- (0600)
after chmod 0400           -r-------- (0400)
  writing to it -> permission denied
new script                 -rw-r--r-- (0644)
after chmod 0755           -rwxr-xr-x (0755)
```

## buffered-io

A system call is expensive compared with copying into memory. Buffering batches many writes into one; `Flush` writes what is left.

**Used in real code:** Logging and writing large outputs.

```sh
go run ./09-file-systems/buffered-io
```

```
writing 100000 log lines

unbuffered  100000 system calls in 252ms
buffered       535 system calls in 26ms
```

## atomic-write

Overwriting in place lets readers see an empty or partial file. Writing a temporary file and renaming it does not.

**Used in real code:** Updating config files, caches and saved state.

```sh
go run ./09-file-systems/atomic-write
```

```
200 updates while another goroutine keeps reading

overwrite in place: 2473 broken reads
write then rename:  0 broken reads
```

## inodes-links

A hard link is another name for the same data. A symlink only stores a path. Data is freed when no name and no open handle remain.

**Used in real code:** Deployment symlinks, and disks that stay full after deleting logs.

```sh
go run ./09-file-systems/inodes-links
```

```
original  inode=38833404 names=2
hardlink  inode=38833404 names=2
symlink   inode=38833405 names=1

deleted original
hardlink  still reads "important data"
symlink   broken: points to a name that is gone

deleted hardlink, no names left
still readable through the open file: "important data"
```

## tail-file

One process appends and another reads. At end of file the reader waits and tries again.

**Used in real code:** `tail -f` and log collectors.

```sh
go run ./09-file-systems/tail-file
```

```
new line: 17:45:44.802 request 1
new line: 17:45:45.002 request 2
new line: 17:45:45.203 request 3
new line: 17:45:45.403 request 4
new line: 17:45:45.604 request 5
```
