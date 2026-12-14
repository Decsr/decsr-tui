package git

import (
	"context"
	"runtime"
	"strings"
	"testing"
)

func TestValidateArgRejectsLeadingDash(t *testing.T) {
	r := newRepo(t)
	if err := r.Checkout("--help"); err == nil {
		t.Fatal("expected Checkout to reject leading '-'")
	}
	if err := r.DeleteRemoteBranch(context.Background(), "--upload-pack=evil", "main"); err == nil {
		t.Fatal("expected DeleteRemoteBranch to reject leading '-' remote")
	}
	if err := r.PushTag(context.Background(), "--exec=evil", "v1"); err == nil {
		t.Fatal("expected PushTag to reject leading '-' remote")
	}
	if err := r.AddWorktree("-bad", "feat", true); err == nil {
		t.Fatal("expected AddWorktree to reject leading '-' path")
	}
	if _, err := r.DiffRangeFiles("--output=evil", "HEAD"); err == nil {
		t.Fatal("expected DiffRangeFiles to reject leading '-' ref")
	}
}

func TestBuildPatchNewAndDeletedHeaders(t *testing.T) {
	r := newRepo(t)
	write(t, r, "new.txt", "a\nb\n")
	d, err := r.DiffFile("new.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	fds := ParseDiff(d)
	if len(fds) != 1 {
		t.Fatalf("expected 1 FileDiff, got %d", len(fds))
	}
	patch := BuildPatch(fds[0], 0, nil, false)
	if !strings.Contains(patch, "@@ -0,0 +1,2 @@") {
		t.Fatalf("unexpected new file hunk header:\n%s", patch)
	}

	commitAll(t, r, "add new.txt")
	if err := r.write("rm", "new.txt"); err != nil {
		t.Fatal(err)
	}
	d, err = r.DiffFile("new.txt", true)
	if err != nil {
		t.Fatal(err)
	}
	fds = ParseDiff(d)
	if len(fds) != 1 {
		t.Fatalf("expected 1 deleted FileDiff, got %d", len(fds))
	}
	patch = BuildPatch(fds[0], 0, nil, true)
	if !strings.Contains(patch, "@@ -1,2 +0,0 @@") {
		t.Fatalf("unexpected deleted file hunk header:\n%s", patch)
	}
}

// The file name keeps its colon: the record is split on NULs, not on ':'.
func TestParseGrepLineColonInName(t *testing.T) {
	h, ok := parseGrepLine([]byte("a:b.txt\x001\x00hello: needle\r"))
	if !ok || h.Path != "a:b.txt" || h.Line != 1 || h.Text != "hello: needle" {
		t.Fatalf("got %+v ok=%v", h, ok)
	}
	for _, bad := range []string{"", "\x001\x00x", "p\x00x\x00y", "p\x001"} {
		if _, ok := parseGrepLine([]byte(bad)); ok {
			t.Errorf("parseGrepLine(%q) accepted", bad)
		}
	}
}

func TestGrepFilenameWithColon(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("':' is not allowed in Windows file names: it names an NTFS alternate data stream, so git never sees a file called a:b.txt")
	}
	r := newRepo(t)
	write(t, r, "a:b.txt", "hello needle\nsecond line\n")
	commitAll(t, r, "colon file")

	hits, err := r.Grep("needle", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("expected 1 hit, got %d (%+v)", len(hits), hits)
	}
	if hits[0].Path != "a:b.txt" || hits[0].Line != 1 {
		t.Fatalf("unexpected hit: %+v", hits[0])
	}
}
