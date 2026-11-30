package git

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// graphRepo builds main (A B C M), feat (F1), side (S), tags, a remote ref and a stash.
func graphRepo(t *testing.T) *Repo {
	t.Helper()
	r := newRepo(t)
	d := r.Dir
	write(t, r, "a.txt", "a\n")
	commitAll(t, r, "A")
	write(t, r, "b.txt", "b\n")
	commitAll(t, r, "B")
	gitCmd(t, d, "checkout", "-q", "-b", "feat")
	write(t, r, "f.txt", "f\n")
	commitAll(t, r, "F1")
	gitCmd(t, d, "checkout", "-q", "main")
	write(t, r, "c.txt", "c\n")
	commitAll(t, r, "C")
	cHash := strings.TrimSpace(gitCmd(t, d, "rev-parse", "HEAD"))
	gitCmd(t, d, "merge", "-q", "--no-ff", "-m", "M", "feat")
	gitCmd(t, d, "tag", "v1")
	gitCmd(t, d, "tag", "-a", "-m", "v2", "v2", cHash)
	gitCmd(t, d, "update-ref", "refs/remotes/origin/main", cHash)
	gitCmd(t, d, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	write(t, r, "a.txt", "changed\n")
	gitCmd(t, d, "stash")
	gitCmd(t, d, "checkout", "-q", "-b", "side", "main~2")
	write(t, r, "s.txt", "s\n")
	commitAll(t, r, "S")
	gitCmd(t, d, "checkout", "-q", "main")
	return r
}

func commitSubjects(cs []Commit) []string {
	var s []string
	for _, c := range cs {
		s = append(s, c.Subject)
	}
	return s
}

func sameSet(t *testing.T, got []Commit, want string) {
	t.Helper()
	g := commitSubjects(got)
	sort.Strings(g)
	w := strings.Fields(want)
	sort.Strings(w)
	if !reflect.DeepEqual(g, w) {
		t.Fatalf("subjects = %v, want set %v", g, w)
	}
}

func parentsAfterChildren(t *testing.T, cs []Commit) {
	t.Helper()
	pos := map[string]int{}
	for i, c := range cs {
		pos[c.Hash] = i
	}
	for i, c := range cs {
		for _, p := range c.Parents {
			if j, ok := pos[p]; ok && j < i {
				t.Fatalf("parent of %s comes before it", c.Subject)
			}
		}
	}
}

func TestLogGraph(t *testing.T) {
	r := graphRepo(t)

	cs, err := r.LogGraph("", false, 0)
	if err != nil {
		t.Fatal(err)
	}
	sameSet(t, cs, "M F1 C B A")
	parentsAfterChildren(t, cs)
	if cs[0].Subject != "M" {
		t.Fatalf("first = %s", cs[0].Subject)
	}
	bySubject := map[string]Commit{}
	for _, c := range cs {
		bySubject[c.Subject] = c
	}
	if got, want := Decorations(bySubject["M"].Refs), []Ref{{"main", RefBranch, true}, {"v1", RefTag, false}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("M refs = %v, want %v", got, want)
	}
	if got, want := Decorations(bySubject["C"].Refs), []Ref{{"v2", RefTag, false}, {"origin/main", RefRemote, false}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("C refs = %v, want %v", got, want)
	}

	all, err := r.LogGraph("", true, 0)
	if err != nil {
		t.Fatal(err)
	}
	sameSet(t, all, "M F1 C B A S")
	parentsAfterChildren(t, all)
	for _, c := range all {
		if strings.HasPrefix(c.Subject, "WIP on") || strings.HasPrefix(c.Subject, "index on") {
			t.Fatalf("stash commit listed: %s", c.Subject)
		}
	}

	two, err := r.LogGraph("", false, 2)
	if err != nil || len(two) != 2 {
		t.Fatalf("limit 2: %d commits, err %v", len(two), err)
	}

	side, err := r.LogGraph("refs/heads/side", false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := commitSubjects(side); !reflect.DeepEqual(got, []string{"S", "B", "A"}) {
		t.Fatalf("side = %v", got)
	}
}

func TestLogGraphEdges(t *testing.T) {
	empty := newRepo(t)
	for _, all := range []bool{false, true} {
		cs, err := empty.LogGraph("", all, 0)
		if err != nil || len(cs) != 0 {
			t.Fatalf("empty repo all=%v: %d commits, err %v", all, len(cs), err)
		}
	}

	r := graphRepo(t)
	gitCmd(t, r.Dir, "checkout", "-q", "--orphan", "fresh")
	cs, err := r.LogGraph("", false, 0)
	if err != nil || len(cs) != 0 {
		t.Fatalf("orphan: %d commits, err %v", len(cs), err)
	}
	cs, err = r.LogGraph("", true, 0)
	if err != nil || len(cs) != 6 {
		t.Fatalf("orphan all: %d commits, err %v", len(cs), err)
	}

	d := graphRepo(t)
	gitCmd(t, d.Dir, "checkout", "-q", "--detach")
	cs, err = d.LogGraph("", false, 1)
	if err != nil || len(cs) != 1 {
		t.Fatalf("detached: %d commits, err %v", len(cs), err)
	}
	refs := Decorations(cs[0].Refs)
	if len(refs) == 0 || refs[0] != (Ref{"HEAD", RefHead, true}) {
		t.Fatalf("detached refs = %v", refs)
	}
}

func TestDecorations(t *testing.T) {
	got := Decorations("HEAD -> refs/heads/main, tag: refs/tags/v1, refs/remotes/origin/main, refs/remotes/origin/HEAD, refs/stash, refs/heads/feat")
	want := []Ref{{"main", RefBranch, true}, {"feat", RefBranch, false}, {"v1", RefTag, false}, {"origin/main", RefRemote, false}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got = Decorations("HEAD, refs/heads/x")
	want = []Ref{{"HEAD", RefHead, true}, {"x", RefBranch, false}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := Decorations(""); len(got) != 0 {
		t.Fatalf("empty = %v", got)
	}
}

func TestResolveCommits(t *testing.T) {
	r := graphRepo(t)
	d := r.Dir
	full := strings.TrimSpace(gitCmd(t, d, "rev-parse", "HEAD"))
	short := strings.TrimSpace(gitCmd(t, d, "rev-parse", "--short", "HEAD"))
	tree := strings.TrimSpace(gitCmd(t, d, "rev-parse", "HEAD^{tree}"))[:7]
	got, err := r.ResolveCommits([]string{short, full, "deadbee", "zz", tree})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{short: full, full: full}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, err := r.ResolveCommits(nil); err != nil || got == nil || len(got) != 0 {
		t.Errorf("empty: %v %v", got, err)
	}
}

func TestResolveCommitsSkipsTagObjects(t *testing.T) {
	r := graphRepo(t)
	d := r.Dir
	tagObj := strings.TrimSpace(gitCmd(t, d, "rev-parse", "v2"))[:7]
	commit := strings.TrimSpace(gitCmd(t, d, "rev-parse", "v2^{commit}"))
	if strings.HasPrefix(commit, tagObj) {
		t.Skip("tag object and commit share a prefix")
	}
	got, err := r.ResolveCommits([]string{tagObj})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got[tagObj]; ok {
		t.Errorf("tag object id resolved to %v", got)
	}
}

func TestFileAt(t *testing.T) {
	r := newRepo(t)
	if _, ok, err := r.FileAt("HEAD", "a.txt", 1<<20); ok || err != nil {
		t.Errorf("new repository: exists %v err %v", ok, err)
	}
	write(t, r, "a.txt", "one\n")
	write(t, r, "my dir/b c.txt", "two\n")
	commitAll(t, r, "A")
	first := strings.TrimSpace(gitCmd(t, r.Dir, "rev-parse", "HEAD"))
	write(t, r, "a.txt", "changed\n")
	write(t, r, "new.txt", "n\n")
	if s, ok, err := r.FileAt(first, "a.txt", 1<<20); err != nil || !ok || s != "one\n" {
		t.Errorf("a.txt: %q %v %v", s, ok, err)
	}
	if s, ok, err := r.FileAt(first, "my dir/b c.txt", 1<<20); err != nil || !ok || s != "two\n" {
		t.Errorf("space: %q %v %v", s, ok, err)
	}
	if _, ok, err := r.FileAt(first, "new.txt", 1<<20); ok || err != nil {
		t.Errorf("uncommitted file: exists %v err %v", ok, err)
	}
	if _, ok, err := r.FileAt("", "a.txt", 1<<20); ok || err != nil {
		t.Errorf("empty rev: exists %v err %v", ok, err)
	}
	commitAll(t, r, "B")
	if s, _, err := r.FileAt(first, "a.txt", 1<<20); err != nil || s != "one\n" {
		t.Errorf("older hash after a newer commit: %q %v", s, err)
	}
	if s, _, err := r.FileAt("HEAD", "a.txt", 1<<20); err != nil || s != "changed\n" {
		t.Errorf("newer commit: %q %v", s, err)
	}
	if _, ok, err := r.FileAt(first, "a.txt", 3); err == nil || !ok {
		t.Errorf("over the limit: exists %v err %v", ok, err)
	}
}

func TestFileAtAppliesContentFilters(t *testing.T) {
	r := newRepo(t)
	gitCmd(t, r.Dir, "config", "filter.upper.smudge", "tr a-z A-Z")
	gitCmd(t, r.Dir, "config", "filter.upper.clean", "tr A-Z a-z")
	write(t, r, ".gitattributes", "*.txt filter=upper\n")
	write(t, r, "x.txt", "hello world\n")
	commitAll(t, r, "A")
	head := strings.TrimSpace(gitCmd(t, r.Dir, "rev-parse", "HEAD"))
	if s, ok, err := r.FileAt(head, "x.txt", 1<<20); err != nil || !ok || s != "HELLO WORLD\n" {
		t.Errorf("filtered text: %q %v %v", s, ok, err)
	}
	if stored := gitCmd(t, r.Dir, "show", head+":x.txt"); stored != "hello world\n" {
		t.Errorf("stored text: %q", stored)
	}
}
