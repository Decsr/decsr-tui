package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/git"
)

const hostile = "ev\x1b[2Jil\x1b]0;pwned\x07\x1b]52;c;QQ==\x1b\\\r\x08\x7f\u009b31m\u0085 na\nme"

var colorSeq = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// unsafeIn reports the first control character left in a frame once its
// colour sequences are taken out, with some of what surrounds it.
func unsafeIn(frame string) (string, bool) {
	s := colorSeq.ReplaceAllString(frame, "")
	for i, r := range s {
		if r != '\n' && (r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)) {
			lo, hi := max(i-20, 0), min(i+20, len(s))
			return fmt.Sprintf("%q", s[lo:hi]), true
		}
	}
	return "", false
}

func TestGitTextIsSafeOnScreen(t *testing.T) {
	trueColor(t)
	m := workspaceModel(t)
	set := func() {
		m.files.files = []git.File{
			{Path: "dir" + hostile + "/f" + hostile + ".go", Staged: ' ', Unstaged: 'M'},
			{Path: "u" + hostile, Staged: '?', Unstaged: '?', Untracked: true},
			{Path: "c" + hostile, Staged: 'U', Unstaged: 'U', Conflicted: true},
		}
		m.branches.all = []git.Branch{
			{Name: "b" + hostile, Head: true, Ahead: 1},
			{Name: "c" + hostile},
			{Name: "origin/r" + hostile, Remote: true},
		}
		m.tags = []git.Tag{{Name: "t" + hostile, Hash: "0123456789abcdef", Subject: "s" + hostile}}
		m.stashes.stashes = []git.Stash{{Index: 0, Ref: "stash@{0}", Subject: "st" + hostile}}
		m.worktrees = []git.Worktree{{Path: "/tmp/wt" + hostile, Branch: "wb" + hostile}}
		m.head.Branch = "hb" + hostile
	}
	set()
	m.log.add("git add -- " + hostile)

	for _, sz := range [][2]int{{120, 40}, {80, 24}, {70, 45}, {45, 18}} {
		w, h := sz[0], sz[1]
		resize(m, w, h)
		set()
		check := func(state string) {
			t.Helper()
			ls := strings.Split(m.View(), "\n")
			if len(ls) != h {
				t.Errorf("%dx%d %s: %d lines", w, h, state, len(ls))
			}
			for i, l := range ls {
				if ansi.StringWidth(l) > w {
					t.Errorf("%dx%d %s: line %d is %d cells", w, h, state, i, ansi.StringWidth(l))
					break
				}
			}
			if bad, ok := unsafeIn(m.View()); ok {
				t.Errorf("%dx%d %s: unsafe text %s", w, h, state, bad)
			}
		}
		popup := func(state string, keys ...string) {
			t.Helper()
			press(m, keys...)
			set()
			if m.popup == nil {
				t.Errorf("%dx%d %s: no popup opened", w, h, state)
			}
			check(state)
			press(m, "esc")
			set()
		}

		for p := panelID(0); p < numPanels; p++ {
			press(m, pk(p))
			set()
			check("panel " + panelNames[p])
		}

		press(m, pk(pFiles))
		set()
		for _, flat := range []bool{false, true} {
			if m.files.tree == flat {
				press(m, "`")
				set()
			}
			check(fmt.Sprintf("files tree=%v", m.files.tree))
		}
		// the filter-free list: put the cursor on the first row
		press(m, "g")
		set()
		popup("files discard", "d")

		press(m, pk(pBranches))
		set()
		for m.branches.tab != tabLocal {
			press(m, "[")
		}
		for i, tab := range []string{"local", "remotes", "tags", "worktrees"} {
			set()
			check("branches " + tab)
			if i == 0 {
				press(m, "g")
				set()
				popup("branch new", "n")
				popup("branch rename", "R")
				popup("branch upstream", "u")
				press(m, "j")
				set()
				popup("branch delete", "d")
				popup("branch merge", "M")
				popup("branch rebase", "r")
			}
			if i == 2 {
				press(m, "g")
				set()
				popup("tag delete", "d")
			}
			if i < 3 {
				press(m, "]")
				set()
			}
		}
		for m.branches.tab != tabLocal {
			press(m, "[")
		}

		press(m, "]", "]", "]")
		set()
		press(m, "g")
		set()
		popup("worktree remove", "d")
		for m.branches.tab != tabLocal {
			press(m, "[")
		}

		press(m, pk(pStash), "j")
		set()
		popup("stash drop", "d")

		press(m, "@")
		set()
		check("command log")
		press(m, "@")
		set()

		fds := git.ParseDiff("diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1,2 +1,2 @@\n x\n-y\n+z\n")
		s := &staging{path: hostile, loaded: true, fd: fds[0]}
		s.build()
		m.main.stg = s
		check("staging")
		m.main.stg = nil

		m.todo = &todoEditor{base: "0123456789abcdef", rows: []git.TodoItem{{Action: "pick", Hash: "0123456789abcdef", Subject: "s" + hostile}}}
		check("rebase todo")
		m.todo.rows[0].Action = "reword"
		popup("rebase reword", "enter")
		m.todo = nil
	}
}

func TestDiffTextIsSafe(t *testing.T) {
	const bad = `ev\033[2Jil\nname.go`
	text := "diff --git \"a/" + bad + "\" \"b/" + bad + "\"\n" +
		"--- \"a/" + bad + "\"\n+++ \"b/" + bad + "\"\n" +
		"@@ -1,2 +1,2 @@ ctx\u009b31m\u0085\n x\n-y\n+z\u009b31m\u0085\n"
	fds := git.ParseDiff(text)
	if len(fds) != 1 || !strings.ContainsRune(fds[0].Path, '\x1b') {
		t.Fatalf("the parsed path does not hold the escape: %+v", fds)
	}
	for i, l := range diffLines(text, "", 80, false) {
		if bad, ok := unsafeIn(l); ok {
			t.Errorf("line %d unsafe: %s", i, bad)
		}
		if strings.Contains(l, "\n") {
			t.Errorf("line %d holds a newline: %q", i, l)
		}
	}

	ren := "diff --git \"a/old" + bad + "\" \"b/new" + bad + "\"\nsimilarity index 100%\n" +
		"rename from \"old" + bad + "\"\nrename to \"new" + bad + "\"\n"
	fds = git.ParseDiff(ren)
	if len(fds) != 1 || !strings.ContainsRune(fds[0].OrigPath, '\x1b') {
		t.Fatalf("the parsed old path does not hold the escape: %+v", fds)
	}
	found := false
	for i, l := range diffLines(ren, "", 200, false) {
		if bad, ok := unsafeIn(l); ok {
			t.Errorf("rename line %d unsafe: %s", i, bad)
		}
		if strings.Contains(l, "Renamed from") {
			found = true
		}
	}
	if !found {
		t.Error("no Renamed from line")
	}

	if got := sanitizeCode("a\u009bb\tc\u0085d"); got != "ab    cd" {
		t.Errorf("sanitizeCode = %q", got)
	}
}

func TestGitNamesAreShownClean(t *testing.T) {
	name := "a\x1b[31mb\x07c\nd"
	const want = "abc d"
	m := workspaceModel(t)

	check := func(what string, it item, key string, n int) {
		t.Helper()
		if s := ansi.Strip(it.styled); strings.Count(s, want) != n {
			t.Errorf("%s: styled %q lacks %q x%d", what, s, want, n)
		}
		if strings.Count(it.plain, want) != n {
			t.Errorf("%s: plain %q lacks %q x%d", what, it.plain, want, n)
		}
		if key != "" && it.key != key {
			t.Errorf("%s: key %q, want %q", what, it.key, key)
		}
	}
	first := func(what string, items []item) item {
		t.Helper()
		if len(items) == 0 {
			t.Fatalf("%s: no rows", what)
		}
		return items[0]
	}

	m.files.tree = false
	m.files.files = []git.File{{Path: name + ".go", Unstaged: 'M', Staged: ' '}}
	check("files flat", first("files flat", m.filesItems(60)), name+".go", 1)

	m.files.tree = true
	m.files.files = []git.File{{Path: name + "/x.go", Unstaged: 'M', Staged: ' '}}
	it := first("files tree", m.filesItems(60))
	check("files tree", it, "", 1)
	if !strings.Contains(it.plain, want+"/") {
		t.Errorf("files tree: plain %q", it.plain)
	}

	m.branches.all = []git.Branch{{Name: name}}
	m.branches.tab = tabLocal
	check("branch", first("branch", m.branchItems(60)), name, 1)

	m.tags = []git.Tag{{Name: name, Hash: "0123456789abcdef", Subject: name}}
	m.branches.tab = tabTags
	check("tag", first("tag", m.branchItems(60)), name, 2)

	m.worktrees = []git.Worktree{{Path: "/tmp/" + name, Branch: name}}
	m.branches.tab = tabWorktrees
	check("worktree", first("worktree", m.branchItems(60)), "/tmp/"+name, 2)

	m.stashes.stashes = []git.Stash{{Index: 0, Ref: "stash@{0}", Subject: name}}
	check("stash", first("stash", m.stashItems(60)), "stash@{0}", 1)

	if got := repoName(&git.Repo{Dir: "/x/" + name}); got != want {
		t.Errorf("repoName = %q", got)
	}
	m.head.Branch = name
	if got := m.branchName(); got != want {
		t.Errorf("branchName = %q", got)
	}

	var l logBuf
	l.add("git add -- " + name)
	if got := l.last(1)[0]; strings.ContainsAny(got, "\x1b\x07") {
		t.Errorf("log line %q", got)
	}
}
