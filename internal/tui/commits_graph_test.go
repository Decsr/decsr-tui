package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/git"
)

// graphModel is a model over main (init B C M), feat (F1, merged into M by a
// merge commit, tagged v1) and side (S, not merged).
func graphModel(t *testing.T) *Model {
	t.Helper()
	m := newTestModel(t, nil)
	d := m.repo.Dir
	commitFile(t, m, "b.txt", "b", "B")
	gitIn(t, d, "checkout", "-q", "-b", "feat")
	commitFile(t, m, "f1.txt", "f", "F1")
	gitIn(t, d, "checkout", "-q", "main")
	commitFile(t, m, "c.txt", "c", "C")
	gitIn(t, d, "merge", "-q", "--no-ff", "-m", "M", "feat")
	gitIn(t, d, "tag", "v1")
	gitIn(t, d, "checkout", "-q", "-b", "side", "HEAD~2")
	commitFile(t, m, "s.txt", "s", "S")
	gitIn(t, d, "checkout", "-q", "main")
	press(m, "R")
	return m
}

// rowOf is the stripped row of the commit with that subject at 60 cells.
func rowOf(m *Model, subject string) string {
	for _, c := range m.commits.commits {
		if c.Subject != subject {
			continue
		}
		for _, it := range m.items(pCommits, 60) {
			if it.key == c.Hash {
				return ansi.Strip(it.styled)
			}
		}
	}
	return ""
}

// shortOf is the short hash of the commit with that subject.
func shortOf(m *Model, subject string) string {
	for _, c := range m.commits.commits {
		if c.Subject == subject {
			return c.Short
		}
	}
	return ""
}

func TestCommitRowsShowTheGraph(t *testing.T) {
	m := graphModel(t)
	if got, want := rowOf(m, "M"), "◯─╮ "+shortOf(m, "M")+" [*main] (v1) M"; got != want {
		t.Fatalf("M row %q, want %q", got, want)
	}
	if got, want := rowOf(m, "F1"), "│ ◯ "+shortOf(m, "F1")+" [feat] F1"; got != want {
		t.Fatalf("F1 row %q, want %q", got, want)
	}
	for sub, pre := range map[string]string{"C": "◯ │ ", "B": "◯─╯ ", "init": "◯   "} {
		if r := rowOf(m, sub); !strings.HasPrefix(r, pre) {
			t.Fatalf("%s row %q, want prefix %q", sub, r, pre)
		}
	}
	if r := rowOf(m, "S"); r != "" {
		t.Fatalf("S is listed in the current branch: %q", r)
	}
	m.focus = pCommits
	v := plain(m)
	if !strings.Contains(v, "◯─╮") || strings.Contains(v, "· all") {
		t.Fatalf("view:\n%s", v)
	}
}

func lastLine(m *Model) string {
	ls := strings.Split(plain(m), "\n")
	return ls[len(ls)-1]
}

func TestAllBranchesToggle(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pCommits), "ctrl+g")
	if !m.commits.all {
		t.Fatal("all is off")
	}
	if v := plain(m); !strings.Contains(v, "5 Commits · all") {
		t.Fatalf("no title in\n%s", v)
	}
	if r := rowOf(m, "S"); !strings.Contains(r, "◯") || !strings.Contains(r, "[side]") {
		t.Fatalf("S row %q", r)
	}
	if f := lastLine(m); !strings.Contains(f, "current branch") {
		t.Fatalf("footer %q", f)
	}
	gitIn(t, m.repo.Dir, "checkout", "-q", "feat")
	press(m, "R")
	pump(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m.focus = pFiles
	if v := plain(m); !strings.Contains(v, pn(pCommits)+" · "+shortOf(m, "F1")) {
		t.Fatalf("no summary in\n%s", v)
	}
	pump(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	press(m, pk(pCommits), "ctrl+g")
	if r := rowOf(m, "S"); r != "" {
		t.Fatalf("S still listed: %q", r)
	}
	if f := lastLine(m); !strings.Contains(f, "all branches") {
		t.Fatalf("footer %q", f)
	}
}

func TestRewriteRefusedOutsideTheCurrentBranch(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pCommits), "ctrl+g")
	selectCommit(t, m, "S")
	before := gitIn(t, m.repo.Dir, "log", "--all", "--format=%H")
	for _, k := range strings.Fields("s f d r ctrl+j ctrl+k e F i A") {
		press(m, k)
		if m.popup != nil || m.todo != nil {
			t.Fatalf("%s: popup %v todo %v", k, m.popup != nil, m.todo != nil)
		}
		if n := ansi.Strip(m.noticeLine()); !strings.Contains(n, "is not in the history of main") {
			t.Fatalf("%s: notice %q", k, n)
		}
		if got := gitIn(t, m.repo.Dir, "log", "--all", "--format=%H"); got != before {
			t.Fatalf("%s changed the history", k)
		}
	}
	press(m, "C")
	if len(m.clip) != 1 {
		t.Fatalf("clip %d", len(m.clip))
	}
	press(m, "g")
	if m.popup == nil {
		t.Fatal("g opened no menu")
	}
	press(m, "esc", "enter")
	if m.commits.sub == nil {
		t.Fatal("enter did not open the files")
	}
	press(m, "esc")
	selectCommit(t, m, "C")
	press(m, "r")
	if m.popup == nil {
		t.Fatal("reword of a commit in the branch is refused")
	}
}

func bindingKeys(m *Model) string {
	var ks []string
	for _, b := range m.bindings() {
		ks = append(ks, b.key)
	}
	return strings.Join(ks, " ")
}

func TestRewriteKeysHiddenOutsideTheCurrentBranch(t *testing.T) {
	m := graphModel(t)
	m.focus = pCommits
	press(m, "ctrl+g")
	selectCommit(t, m, "S")
	if got := bindingKeys(m); got != "enter ctrl+g g C V t esc" {
		t.Fatalf("keys %q", got)
	}
	selectCommit(t, m, "C")
	if got := " " + bindingKeys(m) + " "; !strings.Contains(got, " r ") || !strings.Contains(got, " s ") || !strings.Contains(got, " i ") {
		t.Fatalf("keys %q", got)
	}
	press(m, "ctrl+g")
	if got := " " + bindingKeys(m) + " "; !strings.Contains(got, " r ") {
		t.Fatalf("keys %q", got)
	}
	if b := m.bindings()[1]; b.desc != "all branches" {
		t.Fatalf("toggle %q", b.desc)
	}
}

func TestStaleViewResultIsDropped(t *testing.T) {
	m := graphModel(t)
	msg := m.loadCmd(true)()
	m.commits.all = true
	pump(m, msg)
	if !m.commits.all || rowOf(m, "S") == "" {
		t.Fatalf("all %v, S row %q", m.commits.all, rowOf(m, "S"))
	}
}

func TestFilterHidesTheGraph(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pCommits), "/")
	typeText(m, "init")
	press(m, "enter")
	its := m.items(pCommits, 60)
	if len(its) != 1 || !strings.Contains(its[0].styled, "init") || strings.Contains(its[0].styled, "◯") {
		t.Fatalf("rows %+v", its)
	}
	m.commits.list.filter = ""
	if r := rowOf(m, "init"); !strings.Contains(r, "◯") {
		t.Fatalf("no graph: %q", r)
	}
}

func TestHistoryOf(t *testing.T) {
	cs := hist("M:C,F2", "F2:F1", "F1:B", "C:B", "S:B", "B:A", "A:")
	join := func(s map[string]bool) string {
		var out []string
		for _, c := range cs {
			if s[c.Hash] {
				out = append(out, c.Hash)
			}
		}
		return strings.Join(out, " ")
	}
	if got := join(historyOf(cs, "M")); got != "M F2 F1 C B A" {
		t.Fatalf("M: %q", got)
	}
	if got := join(historyOf(cs, "S")); got != "S B A" {
		t.Fatalf("S: %q", got)
	}
	for _, h := range []string{"", "zz"} {
		if n := len(historyOf(cs, h)); n != 0 {
			t.Fatalf("%q: %d", h, n)
		}
	}
}

func TestCommitRowFits(t *testing.T) {
	m := graphModel(t)
	c := git.Commit{Hash: "h0", Short: "abc1234", Subject: strings.Repeat("word ", 20),
		Refs: "HEAD -> refs/heads/main, refs/heads/a-very-long-branch-name-that-goes-on, tag: refs/tags/v1, refs/remotes/origin/main"}
	cs := []git.Commit{c}
	for _, w := range []int{25, 30, 36, 60, 120} {
		it := m.commitRows(cs, buildLanes(cs), w)[0]
		if lenW(it.styled) > w {
			t.Fatalf("w=%d: %d cells", w, lenW(it.styled))
		}
		s := ansi.Strip(it.styled)
		if !strings.HasSuffix(s, "…") {
			t.Fatalf("w=%d: %q", w, s)
		}
		if w == 36 && !strings.Contains(s, "[*main] +3") {
			t.Fatalf("w=36: %q", s)
		}
		if w == 120 {
			for _, want := range []string{"[*main]", "(v1)", "[origin/main]", "[a-very-long-branch"} {
				if !strings.Contains(s, want) {
					t.Fatalf("w=120: no %q in %q", want, s)
				}
			}
			i := strings.Index(s, "[a-very-long-branch")
			j := strings.Index(s[i:], "]")
			chip := s[i : i+j+1]
			if !strings.HasSuffix(chip, "…]") || lenW(chip) > 22 {
				t.Fatalf("chip %q", chip)
			}
		}
	}
	var specs []string
	for i := 0; i < 10; i++ {
		specs = append(specs, "t"+itoa(i)+":p"+itoa(i))
	}
	tips := hist(specs...)
	for i := range tips {
		tips[i].Short, tips[i].Subject = "h"+itoa(i), "s"+itoa(i)
	}
	rows := m.commitRows(tips, buildLanes(tips), 25)
	for i, it := range rows {
		s := ansi.Strip(it.styled)
		if lenW(it.styled) > 25 || !strings.Contains(s, tips[i].Short) {
			t.Fatalf("row %d %q", i, s)
		}
	}
	if s := ansi.Strip(rows[9].styled); !strings.Contains(s[:strings.Index(s, "h9")], "…") {
		t.Fatalf("graph not cut: %q", s)
	}
}

func TestChipsTakeTheRoom(t *testing.T) {
	m := graphModel(t)
	row := func(refs string) string {
		cs := []git.Commit{{Hash: "h", Short: "abc1234", Subject: "chore: bump the version", Refs: refs}}
		it := m.commitRows(cs, buildLanes(cs), 30)[0]
		if lenW(it.styled) > 30 {
			t.Fatalf("%q: %d cells", refs, lenW(it.styled))
		}
		return ansi.Strip(it.styled)
	}
	if s := row("refs/remotes/origin/main"); !strings.Contains(s, "[origin/main]") || strings.Contains(s, "+1") {
		t.Fatalf("row %q", s)
	}
	if s := row("refs/heads/feat/login, refs/remotes/origin/feat/login"); !strings.Contains(s, "[feat/login] +1") {
		t.Fatalf("row %q", s)
	}
}

func TestHostileSubjectIsSanitized(t *testing.T) {
	m := graphModel(t)
	c := git.Commit{Hash: "h", Short: "abc1234", Subject: "\x1b[31mred\x1b]0;title\x07 end", Refs: "refs/heads/ok"}
	cs := []git.Commit{c}
	s := m.commitRows(cs, buildLanes(cs), 80)[0].styled
	for _, bad := range []string{"\x1b[31m", "\x1b]0;", "\x07"} {
		if strings.Contains(s, bad) {
			t.Fatalf("row holds %q", bad)
		}
	}
	if !strings.Contains(s, "red") || !strings.Contains(s, "end") {
		t.Fatalf("row %q", s)
	}
}

func TestGraphWithoutCommits(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	m, err := New(dir, fakeAgent(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	pump(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	drain(m, m.startup())
	press(m, pk(pCommits), "ctrl+g")
	if m.popup != nil || len(m.items(pCommits, 60)) != 0 || !strings.Contains(plain(m), "no commits") {
		t.Fatalf("popup %v rows %d", m.popup != nil, len(m.items(pCommits, 60)))
	}

	g := graphModel(t)
	gitIn(t, g.repo.Dir, "checkout", "-q", "--detach")
	press(g, "R")
	if r := rowOf(g, "M"); !strings.Contains(r, "[*HEAD]") {
		t.Fatalf("M row %q", r)
	}
}
