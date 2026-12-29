// Atomic write: replace a file so that readers never see it half-written.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

const updates = 200

var config = bytes.Repeat([]byte("x"), 256<<10) // a 256 KB config file

func main() {
	// /var/tmp is on the real disk, so Sync does real work there.
	dir, err := os.MkdirTemp("/var/tmp", "atomic-*")
	check(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config")

	fmt.Printf("%d updates while another goroutine keeps reading\n\n", updates)
	fmt.Printf("overwrite in place: %d broken reads\n", test(path, overwrite))
	fmt.Printf("write then rename:  %d broken reads\n", test(path, replace))
}

// overwrite empties the file first and then fills it: readers can see the gap.
func overwrite(path string) {
	check(os.WriteFile(path, config, 0o644))
}

// replace writes a new file beside the old one, then swaps the names in one step.
func replace(path string) {
	temp, err := os.CreateTemp(filepath.Dir(path), "new-*") // must be on the same disk
	check(err)
	_, err = temp.Write(config)
	check(err)
	check(temp.Sync()) // force the data to disk before it gets the real name
	check(temp.Close())
	check(os.Rename(temp.Name(), path)) // atomic: readers see the old file or the new one

	dir, err := os.Open(filepath.Dir(path))
	check(err)
	check(dir.Sync()) // make the rename itself survive a power cut
	check(dir.Close())
}

// test counts the reads that returned an incomplete file.
func test(path string, update func(string)) int {
	update(path) // make sure the file exists
	var done atomic.Bool
	var wg sync.WaitGroup
	broken := 0

	wg.Go(func() {
		for !done.Load() {
			data, err := os.ReadFile(path)
			check(err)
			if len(data) != len(config) {
				broken++
			}
		}
	})
	for range updates {
		update(path)
	}
	done.Store(true)
	wg.Wait()
	return broken
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
