// Inodes and links: a file name is only a pointer to the file's data (the inode).
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"syscall"
)

func main() {
	dir, err := os.MkdirTemp("", "links-*")
	check(err)
	defer os.RemoveAll(dir)

	original := filepath.Join(dir, "original")
	hard := filepath.Join(dir, "hardlink")
	soft := filepath.Join(dir, "symlink")
	check(os.WriteFile(original, []byte("important data"), 0o644))
	check(os.Link(original, hard))    // a second name for the same inode
	check(os.Symlink(original, soft)) // a small file that stores the path of another

	for _, path := range []string{original, hard, soft} {
		info, err := os.Lstat(path) // Lstat describes the link itself
		check(err)
		stat := info.Sys().(*syscall.Stat_t) // the raw details from the kernel
		fmt.Printf("%-9s inode=%d names=%d\n", filepath.Base(path), stat.Ino, stat.Nlink)
	}

	// Keep the file open, then remove its names one by one.
	open, err := os.Open(hard)
	check(err)
	defer open.Close()

	check(os.Remove(original))
	fmt.Println("\ndeleted original")
	read("hardlink", hard)
	read("symlink", soft)

	check(os.Remove(hard))
	fmt.Println("\ndeleted hardlink, no names left")
	// The data stays on disk until the last open handle is closed.
	data, err := io.ReadAll(open)
	check(err)
	fmt.Printf("still readable through the open file: %q\n", data)
}

func read(name, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("%-9s broken: points to a name that is gone\n", name)
		return
	}
	fmt.Printf("%-9s still reads %q\n", name, data)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
