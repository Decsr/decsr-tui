package git

import (
	"strings"
	"testing"
)

func TestFixupIntoRefusesAForeignCommit(t *testing.T) {
	r := newRepo(t)
	write(t, r, "a.txt", "a\n")
	commitAll(t, r, "one")
	write(t, r, "b.txt", "b\n")
	commitAll(t, r, "two")
	gitCmd(t, r.Dir, "checkout", "-q", "-b", "side", "HEAD~1")
	write(t, r, "s.txt", "s\n")
	commitAll(t, r, "own")
	tip := strings.TrimSpace(gitCmd(t, r.Dir, "rev-parse", "HEAD"))
	gitCmd(t, r.Dir, "checkout", "-q", "main")
	first := strings.TrimSpace(gitCmd(t, r.Dir, "rev-list", "--max-parents=0", "HEAD"))
	write(t, r, "c.txt", "c\n")
	if err := r.StageAll(); err != nil {
		t.Fatal(err)
	}
	err := r.FixupInto(tip)
	if err == nil || !strings.Contains(err.Error(), "not on the current branch history") {
		t.Fatalf("FixupInto error %v", err)
	}
	if got := strings.TrimSpace(gitCmd(t, r.Dir, "log", "-1", "--format=%s")); got != "two" {
		t.Fatalf("last subject %q, a fixup commit was made", got)
	}
	for hash, want := range map[string]bool{"HEAD": true, first: true, tip: false, "nonsense": false} {
		if got := r.InHead(hash); got != want {
			t.Fatalf("InHead(%q) = %v, want %v", hash, got, want)
		}
	}
}
