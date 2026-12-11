package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupConflict(t *testing.T) *Repo {
	t.Helper()
	r := newRepo(t)
	write(t, r, "c.txt", "base\n")
	commitAll(t, r, "base")

	gitCmd(t, r.Dir, "checkout", "-b", "side")
	write(t, r, "c.txt", "theirs\n")
	commitAll(t, r, "theirs")

	gitCmd(t, r.Dir, "checkout", "main")
	write(t, r, "c.txt", "ours\n")
	commitAll(t, r, "ours")

	_ = r.Merge("side")
	return r
}

func TestResolveConflictModes(t *testing.T) {
	for _, tc := range []struct {
		mode string
		want string
	}{
		{"ours", "ours\n"},
		{"theirs", "theirs\n"},
		{"both", "ours\ntheirs\n"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			r := setupConflict(t)
			if err := r.ResolveConflict("c.txt", tc.mode); err != nil {
				t.Fatalf("ResolveConflict(%s): %v", tc.mode, err)
			}
			b, err := os.ReadFile(filepath.Join(r.Dir, "c.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tc.want {
				t.Fatalf("content = %q, want %q", string(b), tc.want)
			}
			_, files, err := r.Status()
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range files {
				if f.Path == "c.txt" && f.Conflicted {
					t.Fatalf("c.txt still conflicted after ResolveConflict(%s)", tc.mode)
				}
			}
		})
	}
}

func TestGrepWithOpts(t *testing.T) {
	r := newRepo(t)
	write(t, r, "sample.txt", "AlphaBeta\nfoo_123_bar\n")
	commitAll(t, r, "add sample")

	hits, err := r.GrepWithOpts("alphabeta", 50, GrepOpts{IgnoreCase: true})
	if err != nil || len(hits) != 1 || !strings.Contains(hits[0].Text, "AlphaBeta") {
		t.Fatalf("case-insensitive grep: hits=%+v err=%v", hits, err)
	}

	hits, err = r.GrepWithOpts("foo_[0-9]+_bar", 50, GrepOpts{Regex: true})
	if err != nil || len(hits) != 1 || hits[0].Line != 2 {
		t.Fatalf("regex grep: hits=%+v err=%v", hits, err)
	}
}
