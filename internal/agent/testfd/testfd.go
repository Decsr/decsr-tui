// Package testfd lets tests assert that code under test released a file.
package testfd

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Track registers a cleanup that closes c (when not nil) and then fails the
// test if this process still holds path open. Call it after t.TempDir so the
// cleanup runs before the directory is removed: on Windows an open file blocks
// that removal. Where /proc/self/fd is missing the open-file check is skipped.
func Track(t *testing.T, path string, c io.Closer) {
	t.Helper()
	t.Cleanup(func() {
		if c != nil {
			if err := c.Close(); err != nil {
				t.Errorf("close: %v", err)
			}
		}
		for _, p := range Open(path) {
			t.Errorf("%s is still open (fd link %s)", path, p)
		}
	})
}

// Open lists the file descriptors of this process that point at path.
func Open(path string) []string {
	links, err := filepath.Glob("/proc/self/fd/*")
	if err != nil {
		return nil
	}
	want, err := filepath.EvalSymlinks(path)
	if err != nil {
		want = path
	}
	var out []string
	for _, l := range links {
		dst, err := os.Readlink(l)
		if err != nil {
			continue
		}
		// SQLite also keeps -wal and -shm companions open.
		if dst == want || dst == want+"-wal" || dst == want+"-shm" || dst == want+"-journal" {
			out = append(out, dst)
		}
	}
	return out
}
