// Directory walk: visit every file in a folder tree, as search and backup tools do.
package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

func main() {
	root, err := os.MkdirTemp("", "walk-*")
	check(err)
	defer os.RemoveAll(root)

	// Build a small project to search through.
	for _, name := range []string{"main.go", "docs/readme.md", "pkg/db/db.go", ".git/config"} {
		path := filepath.Join(root, name)
		check(os.MkdirAll(filepath.Dir(path), 0o755)) // create parent folders
		check(os.WriteFile(path, []byte("sample content of "+name), 0o644))
	}

	files, bytes := 0, int64(0)
	// WalkDir calls this function once for every file and folder under root.
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err // for example, a folder we may not read
		}
		name, _ := filepath.Rel(root, path) // path without the temporary folder

		if entry.IsDir() {
			if entry.Name() == ".git" {
				fmt.Println("skip ", name+"/")
				return fs.SkipDir // do not look inside
			}
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		files++
		bytes += info.Size()

		kind := "file "
		if filepath.Ext(path) == ".go" {
			kind = "go   "
		}
		fmt.Println(kind, name)
		return nil
	})
	check(err)
	fmt.Printf("\n%d files, %d bytes\n", files, bytes)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
