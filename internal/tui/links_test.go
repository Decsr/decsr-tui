package tui

import (
	"errors"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/git"
)

// linkT0 is the time the steps of the link tests are counted from.
var linkT0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// commitStep is a done command step that ran git commit and printed the commit line of hash.
func commitStep(id, hash string) agent.Activity {
	in := "git commit -m K\n\n"
	return agent.Activity{ID: id, Kind: agent.KindCommand, State: agent.StateDone, Title: "git commit",
		Detail: in + "[main " + hash + "] K", OutAt: len(in)}
}

// doneEdit is a done edit step of file.
func doneEdit(id, file string, at time.Time) agent.Activity {
	return agent.Activity{ID: id, Kind: agent.KindEdit, State: agent.StateDone, Title: "Edit " + file, File: file, At: at}
}

// shown is a with the directory its relative file is taken from and the text it wrote.
func shown(a agent.Activity, dir, text string) agent.Activity {
	a.Dir, a.NewText = dir, text
	return a
}

// linkModel is a model over twoSessions in a repository with the commit K and
// five changed files; live1 has the steps the link tests read.
func linkModel(t *testing.T) (*Model, *fakeSource) {
	t.Helper()
	src := twoSessions()
	m := newTestModel(t, src)
	dir := m.repo.Dir
	commitFile(t, m, "k.txt", "k\n", "K")
	short := shortOf(m, "K")
	writeFile(t, dir, "a.txt", lines(11))
	for _, f := range []string{"b.txt", "c.txt", "d.txt", "dir/e.txt"} {
		writeFile(t, dir, f, "x\n")
	}
	for i := range src.sessions {
		src.sessions[i].Cwd = dir
	}
	for _, id := range []string{"live1", "old1"} {
		editSnap(src, id, func(s *agent.Snapshot) { s.Session.Cwd = dir })
	}
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Activities = append(s.Activities,
			shown(doneEdit("e1", dir+"/a.txt", linkT0.Add(time.Second)), dir, "line11\n"),
			agent.Activity{ID: "e3", Kind: agent.KindEdit, State: agent.StateFailed, File: "c.txt", Dir: dir, At: linkT0},
			agent.Activity{ID: "x1", Kind: agent.KindCommand, State: agent.StateDone, Detail: "sed -i s/a/b/ d.txt"},
			commitStep("g1", short),
			commitStep("g2", "deadbee"),
		)
		for i := range s.Subagents {
			if s.Subagents[i].ID == "sa1" {
				s.Subagents[i].Activities = append(s.Subagents[i].Activities,
					agent.Activity{ID: "e2", Kind: agent.KindWrite, State: agent.StateDone, File: "b.txt", Dir: dir, NewText: "x\n", At: linkT0.Add(2 * time.Second)},
					shown(doneEdit("e5", "dir/e.txt", linkT0.Add(3*time.Second)), dir, "x\n"))
			}
		}
	})
	press(m, "R")
	tick(m)
	return m, src
}

// fileRowOf is the stripped row of the file path in the Files list at 40 cells.
func fileRowOf(m *Model, path string) string {
	for _, it := range m.items(pFiles, 40) {
		if it.key == path {
			return ansi.Strip(it.styled)
		}
	}
	return ""
}

func TestRepoPath(t *testing.T) {
	// abs turns a Unix-style absolute path into one of the current system.
	abs := func(p string) string {
		if runtime.GOOS == "windows" && strings.HasPrefix(p, "/") {
			return "C:" + filepath.FromSlash(p)
		}
		return p
	}
	cases := []struct {
		file, dir string
		want      string
		ok        bool
	}{
		{"/r/p/a.txt", "", "a.txt", true},
		{"/r/p/d/e.txt", "", "d/e.txt", true},
		{"b.txt", "/r/p", "b.txt", true},
		{"b.txt", "", "", false},
		{"d/x.txt", "", "", false},
		{"package.json", "/r/p/packages/web", "packages/web/package.json", true},
		{"d/../b.txt", "/r/p", "b.txt", true},
		{"/r/p", "", "", false},
		{"/r/q/a.txt", "", "", false},
		{"../x", "/r/p", "", false},
		{"a.txt", "/r/q", "", false},
		{"", "/r/p", "", false},
	}
	for _, c := range cases {
		got, ok := repoPath(abs(c.file), abs(c.dir), abs("/r/p"))
		if got != c.want || ok != c.ok {
			t.Errorf("repoPath(%q, %q) = %q, %v; want %q, %v", c.file, c.dir, got, ok, c.want, c.ok)
		}
	}
}

func TestScanLinks(t *testing.T) {
	m, _ := linkModel(t)
	tr := m.store.tracked["live1"]
	sl := scanLinks(tr.snap, tr.nodes, m.repo.Dir)
	short := shortOf(m, "K")
	if len(sl.files) != 3 {
		t.Fatalf("files = %+v", sl.files)
	}
	for path, want := range map[string]stepRef{
		"a.txt":     {act: "e1", node: rootID},
		"b.txt":     {act: "e2", node: "sa1", sub: true},
		"dir/e.txt": {act: "e5", node: "sa1", sub: true},
	} {
		got, ok := sl.files[path]
		if !ok || got.act != want.act || got.node != want.node || got.sub != want.sub || got.sid != "live1" || got.runner != "claude" {
			t.Errorf("files[%s] = %+v, want %+v", path, got, want)
		}
	}
	if len(sl.commits) != 2 || sl.commits[short].act != "g1" || sl.commits["deadbee"].act != "g2" {
		t.Fatalf("commits = %+v", sl.commits)
	}
}

func TestFileMarks(t *testing.T) {
	m, _ := linkModel(t)
	g, sub := runnerGlyph("claude", iconsUnicode), "◈"
	m.files.tree = false
	for _, it := range m.items(pFiles, 40) {
		if lenW(it.styled) > 40 {
			t.Errorf("row %q is wider than 40", ansi.Strip(it.styled))
		}
	}
	for path, want := range map[string]string{"a.txt": g, "b.txt": sub, "dir/e.txt": sub} {
		if r := fileRowOf(m, path); !strings.HasSuffix(r, want) {
			t.Errorf("row of %s = %q, want the end %q", path, r, want)
		}
	}
	for _, path := range []string{"c.txt", "d.txt"} {
		r := fileRowOf(m, path)
		if r == "" || strings.Contains(r, g) || strings.Contains(r, sub) {
			t.Errorf("row of %s = %q, want no mark", path, r)
		}
	}
	if r := fileRowOf(m, "k.txt"); r != "" {
		t.Errorf("k.txt is listed: %q", r)
	}
	m.files.tree = true
	var folder, leaf string
	for _, it := range m.items(pFiles, 40) {
		switch it.key {
		case "/dir":
			folder = ansi.Strip(it.styled)
		case "dir/e.txt":
			leaf = ansi.Strip(it.styled)
		}
	}
	if !strings.HasSuffix(leaf, sub) || !strings.Contains(leaf, "e.txt") || folder == "" || strings.Contains(folder, sub) {
		t.Fatalf("tree rows: folder %q, leaf %q", folder, leaf)
	}
}

func TestFileMarkIsTheLatestEdit(t *testing.T) {
	m, src := linkModel(t)
	dir := m.repo.Dir
	m.files.tree = false
	for at, want := range map[time.Duration]string{5 * time.Second: runnerGlyph("codex", iconsUnicode), 0: runnerGlyph("claude", iconsUnicode)} {
		editSnap(src, "old1", func(s *agent.Snapshot) {
			s.Session.Runner = "codex"
			s.Activities = []agent.Activity{shown(doneEdit("o9", dir+"/a.txt", linkT0.Add(at)), dir, "line11\n")}
		})
		m.store.unfolded["old1"] = true
		tick(m)
		if r := fileRowOf(m, "a.txt"); !strings.HasSuffix(r, want) {
			t.Fatalf("edit at +%v: row %q, want the end %q (dir %s)", at, r, want, dir)
		}
	}
}

func TestFileMarksOnlyFromTheOpenWorktree(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	writeFile(t, main, "a.txt", lines(12))
	editSnap(src, "old1", func(s *agent.Snapshot) {
		s.Session.Cwd = wt
		s.Activities = []agent.Activity{doneEdit("w1", "a.txt", linkT0), doneEdit("w2", wt+"/a.txt", linkT0)}
	})
	m.store.unfolded["old1"] = true
	press(m, "R")
	tick(m)
	m.files.tree = false
	r := fileRowOf(m, "a.txt")
	if r == "" || strings.Contains(r, runnerGlyph("claude", iconsUnicode)) || strings.Contains(r, "◈") {
		t.Fatalf("row of a.txt = %q, want no mark", r)
	}
	if _, ok := m.scans["old1"]; !ok {
		t.Fatal("old1 was not scanned")
	}
}

func TestCommitMarks(t *testing.T) {
	m, _ := linkModel(t)
	g := runnerGlyph("claude", iconsUnicode)
	if r := rowOf(m, "K"); !strings.HasSuffix(r, g) {
		t.Fatalf("row of K = %q", r)
	}
	if r := rowOf(m, "init"); strings.Contains(r, g) {
		t.Fatalf("row of init = %q", r)
	}
	if full, ok := m.hashes["deadbee"]; !ok || full != "" {
		t.Fatalf("hashes[deadbee] = %q, %v", full, ok)
	}
	if m.popup != nil {
		t.Fatal("a popup is open")
	}

	m2, src, _, wt := twoWorktrees(t)
	writeFile(t, wt, "w.txt", "w\n")
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "W")
	tip := strings.TrimSpace(gitIn(t, wt, "rev-parse", "--short", "HEAD"))
	editSnap(src, "old1", func(s *agent.Snapshot) {
		s.Activities = append(s.Activities, commitStep("w1", tip))
	})
	m2.store.unfolded["old1"] = true
	press(m2, "R")
	tick(m2)
	press(m2, pk(pCommits), "ctrl+g")
	if r := rowOf(m2, "W"); r == "" || !strings.HasSuffix(r, g) {
		t.Fatalf("row of W = %q", r)
	}
}

func TestMarkedCommitRowFits(t *testing.T) {
	m := newTestModel(t, nil)
	c := git.Commit{Hash: strings.Repeat("a", 40), Short: "aaaaaaa", Subject: strings.Repeat("long subject ", 10)}
	m.links.commits = map[string]stepRef{c.Hash: {runner: "claude"}}
	g := runnerGlyph("claude", iconsUnicode)
	for _, w := range []int{25, 36, 60} {
		it := m.commitRows([]git.Commit{c}, nil, w)[0]
		s := ansi.Strip(it.styled)
		if lenW(it.styled) > w || !strings.HasSuffix(s, " "+g) || !strings.Contains(s, "…") {
			t.Errorf("w=%d: row %q (%d cells)", w, s, lenW(it.styled))
		}
	}
}

func TestMarksGoWhenTheSessionIsNoLongerTracked(t *testing.T) {
	m, src := linkModel(t)
	editSnap(src, "old1", func(s *agent.Snapshot) {
		s.Activities = []agent.Activity{shown(doneEdit("o9", m.repo.Dir+"/d.txt", linkT0), "", "x\n")}
	})
	m.store.unfolded["old1"] = true
	tick(m)
	m.files.tree = false
	if r := fileRowOf(m, "d.txt"); !strings.HasSuffix(r, runnerGlyph("claude", iconsUnicode)) {
		t.Fatalf("row of d.txt = %q, want a mark", r)
	}
	m.store.unfolded["old1"] = false
	m.agents.follow = false
	m.agents.list.key = "live1"
	tick(m)
	if r := fileRowOf(m, "d.txt"); r == "" || strings.HasSuffix(r, runnerGlyph("claude", iconsUnicode)) {
		t.Fatalf("row of d.txt = %q, want no mark", r)
	}
	if _, ok := m.scans["old1"]; ok {
		t.Fatal("old1 is still scanned")
	}
}

func TestScanOnlyWhenChanged(t *testing.T) {
	m, _ := linkModel(t)
	tr := m.store.tracked["live1"]
	before := reflect.ValueOf(m.scans["live1"].files).Pointer()
	pump(m, agentMsg{id: "live1", gen: tr.gen, changed: false, snap: tr.snap})
	if got := reflect.ValueOf(m.scans["live1"].files).Pointer(); got != before {
		t.Fatal("a poll that changed nothing scanned the session")
	}
	pump(m, agentMsg{id: "live1", gen: tr.gen, changed: true, snap: tr.snap})
	if got := reflect.ValueOf(m.scans["live1"].files).Pointer(); got == before {
		t.Fatal("a poll that changed something did not scan the session")
	}
}

func TestHashesAreAskedOnce(t *testing.T) {
	m, _ := linkModel(t)
	if m.resolving {
		t.Fatal("still resolving")
	}
	for _, h := range []string{shortOf(m, "K"), "deadbee"} {
		if _, ok := m.hashes[h]; !ok {
			t.Errorf("hash %s was not asked", h)
		}
	}
	if cmd := m.relink(); cmd != nil {
		t.Fatal("relink asks again for known hashes")
	}
}

func TestScanLinksTakesRelativePathsFromTheStepDirectory(t *testing.T) {
	snap := agent.Snapshot{Session: agent.Session{ID: "s", Cwd: "/r/p"}}
	nodes := []wnode{{id: rootID, runner: "codex", acts: []agent.Activity{
		{ID: "p1", Kind: agent.KindEdit, State: agent.StateDone, File: "package.json", Dir: "/r/p/packages/web", At: linkT0},
		{ID: "p2", Kind: agent.KindEdit, State: agent.StateDone, File: "other.json", At: linkT0},
	}}}
	sl := scanLinks(snap, nodes, "/r/p")
	if len(sl.files) != 1 || sl.files["packages/web/package.json"].act != "p1" {
		t.Fatalf("files = %+v", sl.files)
	}
	if _, ok := sl.files["package.json"]; ok {
		t.Fatal("package.json of the root is marked")
	}
}

func TestEditShows(t *testing.T) {
	cases := []struct {
		name, old, new, head, work string
		gone                       bool
		want                       bool
	}{
		{name: "added line, not committed", new: "new line\n", head: "a\nb\n", work: "a\nnew line\nb\n", want: true},
		{name: "committed, another line by hand", new: "new line\n", head: "a\nnew line\nb\n", work: "a\nnew line\nB by hand\n"},
		{name: "removed line", old: "old line\n", head: "a\nold line\n", work: "a\n", want: true},
		{name: "new file", new: "x\ny\n", work: "x\ny\n", want: true},
		{name: "text is gone", new: "new line\n", head: "a\n", work: "a\nsomething else\n"},
		{name: "only blank lines", new: "\n  \n", head: "a\n", work: "a\n\n  \n"},
		{name: "crlf", new: "new line\n", head: "a\r\n", work: "a\r\nnew line\r\n", want: true},
		{name: "one of two already in HEAD", new: "a\nfresh\n", head: "a\n", work: "a\nfresh\n", want: true},
		{name: "a part of a line", old: "foo(1)", new: "foo(2)", head: "\tx := foo(1)\n", work: "\tx := foo(2)\n", want: true},
		{name: "the indent left out", old: "timeout: 30", new: "timeout: 60", head: "  timeout: 30\n", work: "  timeout: 60\n", want: true},
		{name: "indented again by a formatter", new: "  timeout: 60\n", head: "x: 1\n", work: "x: 1\n\ttimeout: 60\n", want: true},
		{name: "the part is committed", old: "foo(1)", new: "foo(2)", head: "\tx := foo(2)\n", work: "\tx := foo(2)\n\ty := 3\n"},
		{name: "HEAD has the added text elsewhere, the removed one goes", old: "foo(1)", new: "foo(2)", head: "a := foo(2)\nb := foo(1)\n", work: "a := foo(2)\nb := foo(2)\n", want: true},
		{name: "a context line that is uncommitted", old: "ctx\nfoo\n", new: "ctx\nbar\n", head: "a\n", work: "a\nctx\nfoo\n"},
		{name: "a deleted file", head: "x\n", gone: true, want: true},
		{name: "a file that is still there", head: "x\n", work: "x\n"},
		{name: "no file at HEAD, none now", gone: true},
	}
	for _, c := range cases {
		headHas := c.head != ""
		if got := editShows(c.old, c.new, c.head, c.work, headHas, c.gone); got != c.want {
			t.Errorf("%s: editShows = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFileMarkOfAPartOfALine(t *testing.T) {
	m, src := linkModel(t)
	dir := m.repo.Dir
	m.files.tree = false
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-q", "-m", "A")
	writeFile(t, dir, "a.txt", strings.Replace(lines(11), "line5", "line-five", 1))
	step := doneEdit("e9", dir+"/a.txt", linkT0.Add(10*time.Second))
	step.OldText, step.NewText = "ne5", "ne-five"
	editSnap(src, "live1", func(s *agent.Snapshot) { s.Activities = append(s.Activities, step) })
	press(m, "R")
	tick(m)
	g := runnerGlyph("claude", iconsUnicode)
	if r := fileRowOf(m, "a.txt"); !strings.HasSuffix(r, g) {
		t.Fatalf("row of a.txt = %q, want its mark", r)
	}
}

func TestProofReadsTheFileAtTheKeyedCommit(t *testing.T) {
	m := newTestModel(t, nil)
	commitFile(t, m, "f.txt", "one\n", "A")
	first := strings.TrimSpace(gitIn(t, m.repo.Dir, "rev-parse", "HEAD"))
	commitFile(t, m, "f.txt", "two\n", "B")
	writeFile(t, m.repo.Dir, "f.txt", "two\nthree\n")
	older := proveEdits(m.repo, []proofReq{{path: "f.txt", key: "k", new: "two", head: first}})
	if !older["f.txt"].ok {
		t.Error("with the older commit the text is not in HEAD, so it shows")
	}
	live := proveEdits(m.repo, []proofReq{{path: "f.txt", key: "k", new: "two", head: strings.TrimSpace(gitIn(t, m.repo.Dir, "rev-parse", "HEAD"))}})
	if live["f.txt"].ok {
		t.Error("with the live commit the text is committed, so it does not show")
	}
}

func TestProofIsNotOkWhenTheFileAtHeadCanNotBeRead(t *testing.T) {
	m := newTestModel(t, nil)
	big := strings.Repeat("x", maxProofBytes+1) + "\n"
	commitFile(t, m, "big.txt", big, "A")
	head := strings.TrimSpace(gitIn(t, m.repo.Dir, "rev-parse", "HEAD"))
	writeFile(t, m.repo.Dir, "big.txt", "fresh\n")
	got := proveEdits(m.repo, []proofReq{{path: "big.txt", key: "k", new: "fresh", head: head}})
	if got["big.txt"].ok {
		t.Error("a HEAD text over the limit gave a proof")
	}
}

func TestFileMarkNeedsTheEditInTheChange(t *testing.T) {
	m, _ := linkModel(t)
	dir := m.repo.Dir
	m.files.tree = false
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-q", "-m", "A")
	writeFile(t, dir, "a.txt", strings.Replace(lines(11), "line3", "line3 by hand", 1))
	press(m, "R")
	tick(m)
	g := runnerGlyph("claude", iconsUnicode)
	if r := fileRowOf(m, "a.txt"); r == "" || strings.HasSuffix(r, g) {
		t.Fatalf("row of a.txt = %q, want no mark", r)
	}
	if r := fileRowOf(m, "b.txt"); !strings.HasSuffix(r, "◈") {
		t.Fatalf("row of b.txt = %q, want its mark", r)
	}
	press(m, pk(pFiles))
	selFileRow(m, "a.txt")
	m.note = notice{}
	press(m, "Y")
	if m.focus != pFiles || m.agents.drill != nil || m.note.text != "" {
		t.Fatalf("focus %d drill %v note %q", m.focus, m.agents.drill, m.note.text)
	}
}

func TestFileMarkGoesWhenTheTextIsGone(t *testing.T) {
	m, _ := linkModel(t)
	dir := m.repo.Dir
	m.files.tree = false
	writeFile(t, dir, "b.txt", "other\n")
	press(m, "R")
	tick(m)
	if r := fileRowOf(m, "b.txt"); r == "" || strings.HasSuffix(r, "◈") {
		t.Fatalf("row of b.txt = %q, want no mark", r)
	}
	writeFile(t, dir, "b.txt", "x\n")
	press(m, "R")
	tick(m)
	if r := fileRowOf(m, "b.txt"); !strings.HasSuffix(r, "◈") {
		t.Fatalf("row of b.txt = %q, want its mark back", r)
	}
}

func TestProofIsAskedOnce(t *testing.T) {
	m, _ := linkModel(t)
	if m.proving {
		t.Fatal("still proving")
	}
	if p, ok := m.proofs["a.txt"]; !ok || !p.ok {
		t.Fatalf("proofs[a.txt] = %+v, %v", p, ok)
	}
	if cmd := m.relink(); cmd != nil {
		t.Fatal("relink asks again for a proved file")
	}
	m.proving = true
	pump(m, proofMsg{dir: "/elsewhere", proofs: map[string]proof{"zz": {key: "k", ok: true}}})
	if _, ok := m.proofs["zz"]; ok || !m.proving {
		t.Fatalf("an answer for another directory was taken: %+v, proving %v", m.proofs, m.proving)
	}
}

func TestLatestIsWhenTheStepFinished(t *testing.T) {
	m, src := linkModel(t)
	dir := m.repo.Dir
	m.files.tree = false
	editSnap(src, "old1", func(s *agent.Snapshot) {
		s.Session.Runner = "codex"
		a := shown(doneEdit("o1", dir+"/a.txt", linkT0), dir, "line11\n")
		a.Duration = 10 * time.Second
		s.Activities = []agent.Activity{a}
	})
	m.store.unfolded["old1"] = true
	tick(m)
	if r := fileRowOf(m, "a.txt"); !strings.HasSuffix(r, runnerGlyph("codex", iconsUnicode)) {
		t.Fatalf("row of a.txt = %q, want the codex mark: it finished last", r)
	}
}

func TestFileMarksFromOtherWorktreeSessionsAreNotShown(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	writeFile(t, main, "a.txt", lines(12))
	editSnap(src, "old1", func(s *agent.Snapshot) {
		s.Session.Cwd = wt
		s.Activities = []agent.Activity{shown(doneEdit("w1", main+"/a.txt", linkT0), "", "line11\nline12\n")}
	})
	m.store.unfolded["old1"] = true
	press(m, "R")
	tick(m)
	m.files.tree = false
	if _, ok := m.scans["old1"]; !ok {
		t.Fatal("old1 was not scanned")
	}
	r := fileRowOf(m, "a.txt")
	if r == "" || strings.Contains(r, runnerGlyph("claude", iconsUnicode)) || strings.Contains(r, "◈") {
		t.Fatalf("row of a.txt = %q, want no mark", r)
	}
}

func TestFileMarkOfTheLaterOfTwoEditsInOneSession(t *testing.T) {
	for _, c := range []struct {
		subAt time.Duration
		want  string
	}{{5 * time.Second, "◈"}, {0, runnerGlyph("claude", iconsUnicode)}} {
		m, src := linkModel(t)
		dir := m.repo.Dir
		m.files.tree = false
		editSnap(src, "live1", func(s *agent.Snapshot) {
			for i := range s.Subagents {
				if s.Subagents[i].ID == "sa1" {
					s.Subagents[i].Activities = append(s.Subagents[i].Activities,
						shown(doneEdit("e6", dir+"/a.txt", linkT0.Add(c.subAt)), dir, "line11\n"))
				}
			}
		})
		tick(m)
		if r := fileRowOf(m, "a.txt"); !strings.HasSuffix(r, c.want) {
			t.Errorf("subagent at +%v: row %q, want the end %q", c.subAt, r, c.want)
		}
	}
}

func TestRunningEditGivesNoMark(t *testing.T) {
	m, src := linkModel(t)
	m.files.tree = false
	editSnap(src, "live1", func(s *agent.Snapshot) {
		a := shown(doneEdit("r1", m.repo.Dir+"/d.txt", linkT0), "", "x\n")
		a.State = agent.StateRunning
		s.Activities = append(s.Activities, a)
	})
	tick(m)
	if r := fileRowOf(m, "d.txt"); r == "" || strings.HasSuffix(r, runnerGlyph("claude", iconsUnicode)) || strings.HasSuffix(r, "◈") {
		t.Fatalf("row of d.txt = %q, want no mark", r)
	}
}

func TestSwitchRepoClearsTheMarks(t *testing.T) {
	m, _ := linkModel(t)
	if len(m.links.files) == 0 || len(m.links.commits) == 0 {
		t.Fatal("the fixture has no marks")
	}
	cmd := m.switchRepo(m.repo.Dir)
	if len(m.links.files) != 0 || len(m.links.commits) != 0 || len(m.proofs) != 0 {
		t.Fatalf("links %+v proofs %+v", m.links, m.proofs)
	}
	drain(m, cmd)
}

func TestHashLookupAnswers(t *testing.T) {
	m, _ := linkModel(t)
	m.resolving = true
	pump(m, hashesMsg{dir: "/elsewhere", asked: []string{"abc1234"}, full: map[string]string{"abc1234": "f"}})
	if _, ok := m.hashes["abc1234"]; ok || !m.resolving {
		t.Fatalf("an answer for another directory was taken: hashes %v resolving %v", m.hashes, m.resolving)
	}
	pump(m, hashesMsg{dir: m.repo.Dir, asked: []string{"abc1234"}, err: errors.New("boom")})
	if _, ok := m.hashes["abc1234"]; ok || m.resolving {
		t.Fatalf("an error stored something or kept resolving: hashes %v resolving %v", m.hashes, m.resolving)
	}
}

func TestUnresolvedHashIsAskedAgainAfterARefresh(t *testing.T) {
	m, src := linkModel(t)
	other := tempDir(t)
	gitIn(t, other, "init", "-q", "-b", "main")
	gitIn(t, other, "config", "user.name", "Test")
	gitIn(t, other, "config", "user.email", "t@example.com")
	gitIn(t, other, "config", "commit.gpgsign", "false")
	writeFile(t, other, "z.txt", "z\n")
	gitIn(t, other, "add", "-A")
	gitIn(t, other, "commit", "-q", "-m", "Z")
	zs := strings.TrimSpace(gitIn(t, other, "rev-parse", "--short", "HEAD"))
	zfull := strings.TrimSpace(gitIn(t, other, "rev-parse", "HEAD"))
	editSnap(src, "live1", func(s *agent.Snapshot) { s.Activities = append(s.Activities, commitStep("z1", zs)) })
	tick(m)
	if full, ok := m.hashes[zs]; !ok || full != "" {
		t.Fatalf("hashes[%s] = %q, %v", zs, full, ok)
	}
	gitIn(t, m.repo.Dir, "fetch", "-q", other, "main")
	tick(m)
	if m.hashes[zs] != "" {
		t.Fatalf("a tick alone resolved %s", zs)
	}
	press(m, "R")
	tick(m)
	if m.hashes[zs] != zfull {
		t.Fatalf("hashes[%s] = %q, want %q", zs, m.hashes[zs], zfull)
	}
}

func TestOldHashAnswerDoesNotBringBackAnEmptyHash(t *testing.T) {
	m, _ := linkModel(t)
	m.scans["live1"].commits["cafe123"] = stepRef{sid: "live1", node: rootID, act: "g9"}
	cmd := m.relink()
	if cmd == nil {
		t.Fatal("relink did not ask for the unknown hash")
	}
	m.forgetUnresolved()
	msg, ok := cmd().(hashesMsg)
	if !ok {
		t.Fatalf("the command did not answer a lookup")
	}
	if again := m.applyHashes(msg); again == nil {
		t.Error("the hash is not asked again")
	}
	if _, has := m.hashes["cafe123"]; has {
		t.Fatalf("the old answer stored the hash: %v", m.hashes)
	}
}

func TestFetchForgetsUnresolvedHashes(t *testing.T) {
	m, src := linkModel(t)
	other := tempDir(t)
	gitIn(t, other, "init", "-q", "-b", "main")
	gitIn(t, other, "config", "user.name", "Test")
	gitIn(t, other, "config", "user.email", "t@example.com")
	gitIn(t, other, "config", "commit.gpgsign", "false")
	writeFile(t, other, "z.txt", "z\n")
	gitIn(t, other, "add", "-A")
	gitIn(t, other, "commit", "-q", "-m", "Z")
	zs := strings.TrimSpace(gitIn(t, other, "rev-parse", "--short", "HEAD"))
	zfull := strings.TrimSpace(gitIn(t, other, "rev-parse", "HEAD"))
	editSnap(src, "live1", func(s *agent.Snapshot) { s.Activities = append(s.Activities, commitStep("z1", zs)) })
	tick(m)
	if full, ok := m.hashes[zs]; !ok || full != "" {
		t.Fatalf("hashes[%s] = %q, %v", zs, full, ok)
	}
	gitIn(t, m.repo.Dir, "fetch", "-q", other, "main")
	pump(m, netDoneMsg{name: "fetch"})
	if m.hashes[zs] != zfull {
		t.Fatalf("hashes[%s] = %q, want %q", zs, m.hashes[zs], zfull)
	}
}
