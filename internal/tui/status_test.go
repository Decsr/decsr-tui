package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/git"
)

// TestPanelOrder checks the names, the jump keys and the tab cycle.
func TestPanelOrder(t *testing.T) {
	m := workspaceModel(t)
	want := []string{"1 Status", "2 Agents", "3 Files", "4 Branches", "5 Commits", "6 Stash"}
	if int(numPanels) != len(want) {
		t.Fatalf("%d panels, want %d", numPanels, len(want))
	}
	for i, w := range want {
		p := panelID(i)
		if pn(p) != w {
			t.Fatalf("pn(%d) = %q, want %q", i, pn(p), w)
		}
		press(m, pk(p))
		if m.focus != p {
			t.Fatalf("key %q focuses %d, want %d", pk(p), m.focus, p)
		}
	}
	press(m, pk(pStatus))
	seen := map[panelID]bool{}
	for i := 0; i < int(numPanels); i++ {
		press(m, "tab")
		seen[m.focus] = true
	}
	if len(seen) != int(numPanels) || m.focus != pStatus {
		t.Fatalf("tab visited %v and ended on %d", seen, m.focus)
	}
}

// TestStatusRow checks the Status panel on the screen and in its title row.
func TestStatusRow(t *testing.T) {
	m := workspaceModel(t)
	repo := filepath.Base(m.repo.Dir)
	press(m, pk(pFiles))
	resize(m, 120, 40)
	v := plain(m)
	for _, w := range []string{pn(pStatus), repo + " → main"} {
		if !strings.Contains(v, w) {
			t.Fatalf("missing %q in\n%s", w, v)
		}
	}
	m.head.Ahead = 2
	row := ""
	for _, l := range strings.Split(plain(m), "\n") {
		if strings.Contains(l, "→") {
			row = ansi.Truncate(l, m.layout().panels[pStatus].w, "")
		}
	}
	if !strings.Contains(row, "↑2") {
		t.Fatalf("the Status row lacks the ahead count: %q", row)
	}
	if got := ansi.Strip(m.statusRow(m.layout().panels[pStatus].w - 5)); !strings.Contains(got, "↑2") {
		t.Fatalf("statusRow lacks the ahead count: %q", got)
	}
	resize(m, 80, 24)
	if v := plain(m); !strings.Contains(v, pn(pStatus)+" · "+repo+" → main") {
		t.Fatalf("missing the title row in\n%s", v)
	}
}

// TestStatusDashboard checks the main pane while Status has focus.
func TestStatusDashboard(t *testing.T) {
	m := workspaceModel(t)
	press(m, pk(pStatus))
	resize(m, 200, 60)
	v := plain(m)
	for _, w := range []string{"git + live agent watcher", "Repo", "BRANCH", "Sessions · 1 live · 0 idle", "Fix things", "Keys", "enter deeper"} {
		if !strings.Contains(v, w) {
			t.Fatalf("missing %q in\n%s", w, v)
		}
	}
	if m.main.title != "Status" {
		t.Fatalf("main title %q", m.main.title)
	}
	stars := strings.TrimSpace(ansi.Strip(renderStars(logoStarsTop)))
	if !strings.Contains(v, stars) {
		t.Fatalf("a wide pane lacks the star rows:\n%s", v)
	}
	resize(m, 100, 30)
	v = plain(m)
	for _, w := range []string{"git + live agent watcher", "Repo"} {
		if !strings.Contains(v, w) {
			t.Fatalf("missing %q at 100x30 in\n%s", w, v)
		}
	}
	if strings.Contains(v, stars) {
		t.Fatalf("the star rows are drawn in a narrow pane:\n%s", v)
	}
	for _, sz := range matrix {
		resize(m, sz[0], sz[1])
		checkView(t, m, sz[0], sz[1])
	}
	for _, w := range []int{20, 61, 62, 100} {
		for h := 1; h <= 60; h++ {
			ls := m.statusBody(w, h)
			if len(ls) > h {
				t.Fatalf("statusBody(%d, %d) has %d rows", w, h, len(ls))
			}
			for _, l := range ls {
				if lenW(l) > w {
					t.Fatalf("statusBody(%d, %d) has a row of %d cells: %q", w, h, lenW(l), ansi.Strip(l))
				}
			}
		}
	}
	e := newTestModel(t, nil)
	press(e, pk(pStatus))
	if v := plain(e); !strings.Contains(v, "no claude sessions for this repo yet") {
		t.Fatalf("missing the empty text in\n%s", v)
	}
}

// TestStatusPanelIsNotAList checks that no list key does anything on Status.
func TestStatusPanelIsNotAList(t *testing.T) {
	m := workspaceModel(t)
	press(m, pk(pStatus))
	for _, k := range []string{"j", "k", "enter", " ", "/"} {
		press(m, k)
		if m.focus != pStatus || m.mainFocus || m.popup != nil {
			t.Fatalf("%q changed the state: focus %d, main focus %v, popup %v", k, m.focus, m.mainFocus, m.popup)
		}
	}
}

// TestStatusCustomContext checks that Status sees the global commands only.
func TestStatusCustomContext(t *testing.T) {
	cfg := config.Default()
	cfg.CustomCommands = []config.Custom{
		{Key: "Y", Context: "files", Description: "files only", Command: "echo files-only", Output: "log"},
		{Key: "U", Context: "global", Description: "everywhere", Command: "echo everywhere", Output: "log"},
	}
	m := newTestModelOpts(t, nil, Options{Config: cfg})
	press(m, pk(pStatus))
	if cmd := m.key(keyMsgFromString("Y")); cmd != nil {
		t.Fatal("a files command ran from Status")
	}
	cmd := m.key(keyMsgFromString("U"))
	if cmd == nil {
		t.Fatal("the global command did not run from Status")
	}
	pump(m, cmd())
	if got := strings.Join(m.log.last(5), "\n"); !strings.Contains(got, "echo everywhere") {
		t.Fatalf("log %q", got)
	}
}

// TestStatusOddRepoStates checks a detached head and a rebase under way.
func TestStatusOddRepoStates(t *testing.T) {
	m := workspaceModel(t)
	gitIn(t, m.repo.Dir, "checkout", "-q", "--detach")
	press(m, "R")
	m.state = git.Rebasing
	row := ansi.Strip(m.statusRow(40))
	for _, w := range []string{"(detached)", "REBASING"} {
		if !strings.Contains(row, w) {
			t.Fatalf("missing %q in %q", w, row)
		}
	}
	// in a 30-cell column the state stays and the long branch is cut with …
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", "feature/a-branch-of-thirty-chars")
	press(m, "R")
	m.state = git.Rebasing
	press(m, pk(pFiles))
	resize(m, 80, 40)
	if line := statusLineOf(t, m); !strings.Contains(line, "REBASING") || !strings.Contains(line, "…") {
		t.Fatalf("the Status row lacks the state or the cut: %q", line)
	}
	gitIn(t, m.repo.Dir, "checkout", "-q", "main")
	press(m, "R")
	m.state = 0
	m.head.Ahead = 2
	if line := statusLineOf(t, m); !strings.Contains(line, "↑2") {
		t.Fatalf("the Status row lacks the ahead count: %q", line)
	}
	press(m, pk(pStatus))
	for _, sz := range matrix {
		resize(m, sz[0], sz[1])
		checkView(t, m, sz[0], sz[1])
	}
}

// statusLineOf is the side-column part of the view line that holds the Status
// row, after checking that no line is wider than the terminal.
func statusLineOf(t *testing.T, m *Model) string {
	t.Helper()
	line := ""
	for _, l := range strings.Split(plain(m), "\n") {
		if ansi.StringWidth(l) > m.w {
			t.Fatalf("line wider than %d: %q", m.w, l)
		}
		if strings.Contains(l, "→") {
			line = ansi.Truncate(l, m.layout().panels[pStatus].w, "")
		}
	}
	if line == "" {
		t.Fatal("no Status row in the view")
	}
	return line
}

// TestDashboardNeverCutsAWord checks the tips and the BRANCH row of the
// dashboard at every width.
func TestDashboardNeverCutsAWord(t *testing.T) {
	m := workspaceModel(t)
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", "feat/one-workspace")
	press(m, "R", pk(pStatus))
	m.head.Ahead = 2
	tips := [][]string{
		{"2 agents", "3 files", "4 branches", "5 commits", "6 stash"},
		{"enter deeper", "esc back", "+ _ screen mode", "? help", "q quit"},
	}
	for w := 30; w <= 130; w++ {
		resize(m, w, 30)
		for _, l := range strings.Split(plain(m), "\n") {
			rest := strings.NewReplacer("untracked", "", "unstaged", "", "staged", "").Replace(l)
			for _, cut := range []string{"untrac", "unstag", "stag"} {
				if strings.Contains(rest, cut) {
					t.Fatalf("w=%d: cut word %q in %q", w, cut, l)
				}
			}
		}
		lay := m.layout()
		if lay.main.w < 5 {
			continue
		}
		var rows []string
		for _, l := range m.statusBody(lay.main.w-4, 40) {
			rows = append(rows, strings.TrimSpace(ansi.Strip(l)))
		}
		seen := 0
		for _, r := range rows {
			for _, set := range tips {
				if !strings.HasPrefix(r, set[0]) {
					continue
				}
				seen++
				ok := false
				for k := 1; k <= len(set); k++ {
					ok = ok || r == strings.Join(set[:k], "  ")
				}
				if !ok {
					t.Fatalf("w=%d: tips row %q is not a run of whole items", w, r)
				}
			}
			if strings.HasPrefix(r, "BRANCH") &&
				!strings.HasSuffix(r, "feat/one-workspace") && !strings.HasSuffix(r, "↑2") && !strings.HasSuffix(r, "…") {
				t.Fatalf("w=%d: BRANCH row %q", w, r)
			}
		}
		if seen != 2 {
			t.Fatalf("w=%d: %d tips rows in %q", w, seen, rows)
		}
	}
}

// TestStatusWithoutSideColumn checks the dashboard where only one window shows.
func TestStatusWithoutSideColumn(t *testing.T) {
	m := workspaceModel(t)
	check := func(label string) {
		t.Helper()
		press(m, pk(pStatus))
		lines := strings.Split(plain(m), "\n")
		if m.focus != pStatus || !strings.Contains(strings.Join(lines, "\n"), "Repo") || !strings.Contains(lines[2], pn(pStatus)) {
			t.Fatalf("%s: focus %d, no dashboard or strip in\n%s", label, m.focus, strings.Join(lines, "\n"))
		}
		press(m, pk(pFiles))
		if v := plain(m); !strings.Contains(v, pn(pFiles)) || m.focus != pFiles {
			t.Fatalf("%s: Files did not come back in\n%s", label, v)
		}
	}
	resize(m, 50, 18)
	check("single")
	resize(m, 120, 40)
	m.mode = modeFull
	check("full")
}

// TestHelpOnStatusHasNoEmptySection checks the help popup of the Status panel.
func TestHelpOnStatusHasNoEmptySection(t *testing.T) {
	m := workspaceModel(t)
	press(m, pk(pStatus), "?")
	body := ansi.Strip(m.popup.body)
	if m.popup == nil || strings.HasPrefix(body, "Status") || !strings.Contains(body, "Global") {
		t.Fatalf("help body %q", body)
	}
}

// TestDashboardListsFiveSessions checks the cap on the session rows.
func TestDashboardListsFiveSessions(t *testing.T) {
	src := &fakeSource{}
	for i := 0; i < 8; i++ {
		id := "s" + itoa(i)
		src.sessions = append(src.sessions, agent.Session{Runner: "claude", ID: id, Title: "Session " + id, Updated: time.Now().Add(-time.Duration(i) * time.Hour)})
	}
	m := newTestModel(t, src)
	press(m, pk(pStatus))
	resize(m, 130, 40)
	if v := plain(m); !strings.Contains(v, "+ 3 more") || !strings.Contains(v, "enter deeper") {
		t.Fatalf("missing the cap row or the tips in\n%s", v)
	}
}

// TestLogoNeverCutsTheTagline checks the one-line mark in narrow panes.
func TestLogoNeverCutsTheTagline(t *testing.T) {
	for w := 10; w <= 40; w++ {
		for _, l := range renderLogo(w, 12) {
			if s := ansi.Strip(l); strings.Contains(s, "…") || ansi.StringWidth(s) > w {
				t.Fatalf("w=%d: %q", w, s)
			}
		}
	}
}

// TestSessionsLabelNamesRunners checks the per-runner counts in the label.
func TestSessionsLabelNamesRunners(t *testing.T) {
	now := time.Now()
	src := &fakeSource{sessions: []agent.Session{
		{Runner: "claude", ID: "c1", Title: "A", Live: true, Updated: now},
		{Runner: "claude", ID: "c2", Title: "B", Updated: now.Add(-time.Hour)},
		{Runner: "codex", ID: "x1", Title: "C", Updated: now.Add(-2 * time.Hour)},
	}}
	m := newTestModel(t, src)
	press(m, pk(pStatus))
	resize(m, 130, 40)
	if v := plain(m); !strings.Contains(v, "1 live 1 idle") || !strings.Contains(v, "0 live 1 idle") {
		t.Fatalf("missing the per-runner counts in\n%s", v)
	}
}
