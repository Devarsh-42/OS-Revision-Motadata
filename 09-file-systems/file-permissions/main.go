// File permissions: who may read, write or run a file.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"syscall"
)

func main() {
	dir, err := os.MkdirTemp("", "perm-*")
	check(err)
	defer os.RemoveAll(dir)

	// The umask removes bits from new files. 022 removes write for group and others.
	syscall.Umask(0o022)
	shared := filepath.Join(dir, "shared.txt")
	check(os.WriteFile(shared, []byte("hi"), 0o666))
	show("asked for 0666, umask 022", shared)

	// A secret, such as an API key: only the owner may read and write it.
	secret := filepath.Join(dir, "secret.key")
	check(os.WriteFile(secret, []byte("token"), 0o600))
	show("secret file", secret)

	check(os.Chmod(secret, 0o400)) // chmod changes permissions: now read-only
	show("after chmod 0400", secret)
	_, err = os.OpenFile(secret, os.O_WRONLY, 0)
	fmt.Println("  writing to it ->", describe(err))

	// A script needs the execute bit (x) before it can be run.
	script := filepath.Join(dir, "deploy.sh")
	check(os.WriteFile(script, []byte("#!/bin/sh\n"), 0o644))
	show("new script", script)
	check(os.Chmod(script, 0o755))
	show("after chmod 0755", script)
}

func show(label, path string) {
	info, err := os.Stat(path)
	check(err)
	// Perm keeps only the permission bits: owner, group, others.
	fmt.Printf("%-26s %v (%#o)\n", label, info.Mode(), info.Mode().Perm())
}

func describe(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	case err == nil:
		return "allowed (you are probably root)"
	}
	return err.Error()
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
