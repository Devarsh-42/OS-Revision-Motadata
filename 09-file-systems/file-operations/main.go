// File operations: create, append, read, rename and delete.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

func main() {
	// A temporary folder keeps the demo away from your own files.
	dir, err := os.MkdirTemp("", "files-*")
	check(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "notes.txt")

	// Create the file (or overwrite it). 0o644: owner can write, others can read.
	check(os.WriteFile(path, []byte("first line\n"), 0o644))
	fmt.Println("created notes.txt")

	// O_APPEND adds to the end instead of overwriting.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	check(err)
	_, err = file.WriteString("second line\n")
	check(err)
	check(file.Close()) // closing can report a failed write, so check it
	fmt.Println("appended a line")

	data, err := os.ReadFile(path)
	check(err)
	fmt.Printf("contents:\n%s", data)

	info, err := os.Stat(path) // details about the file, without opening it
	check(err)
	fmt.Printf("size: %d bytes\n", info.Size())

	renamed := filepath.Join(dir, "archive.txt")
	check(os.Rename(path, renamed))
	fmt.Println("renamed to archive.txt")

	check(os.Remove(renamed))
	// The correct way to test for "file not found".
	_, err = os.Stat(renamed)
	fmt.Println("deleted, exists now?", !errors.Is(err, fs.ErrNotExist))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
