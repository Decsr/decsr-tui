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

// TestActivityViewOrder checks 1..6 Activity views, Tab focus toggling, and Ctrl+B sidebar toggle.
func TestActivityViewOrder(t *testing.T) {
	m := workspaceModel(t)
	press(m, "1")
	if m.activity != actExplorer {
		t.Fatalf("1: activity=%v, want Explorer", m.activity)
	}
	press(m, "3")
	if m.activity != actSCM {
		t.Fatalf("3: activity=%v, want Source Control", m.activity)
	}
	press(m, "5")
	if m.activity != actAgents || m.focus != pAgent {
		t.Fatalf("5: activity=%v focus=%v", m.activity, m.focus)
	}
	press(m, "tab")
	if !m.mainFocus {
		t.Fatal("tab should focus Left Preview pane")
	}
	press(m, "tab")
	if m.mainFocus {
		t.Fatal("second tab should return focus to Right Sidebar")
	}
	press(m, "ctrl+b")
	if m.sidebarOpen || !m.mainFocus {
		t.Fatalf("ctrl+b should collapse sidebar and focus preview: open=%v mainFocus=%v", m.sidebarOpen, m.mainFocus)
	}
	press(m, "ctrl+b")
	if !m.sidebarOpen || m.mainFocus {
		t.Fatalf("second ctrl+b should reopen sidebar: open=%v mainFocus=%v", m.sidebarOpen, m.mainFocus)
	}
}

// TestHeaderShowsRepoAndAhead checks repo name, branch, and ahead indicator in the top bar.
func TestHeaderShowsRepoAndAhead(t *testing.T) {
	m := workspaceModel(t)
	repo := filepath.Base(m.repo.Dir)
	press(m, pk(pFiles))
	resize(m, 140, 40)
	h := ansi.Strip(m.headerLine())
	for _, w := range []string{"DECSR", "SOURCE CONTROL", repo, "main"} {
		if !strings.Contains(h, w) {
			t.Fatalf("missing %q in header %q", w, h)
		}
	}
	m.head.Ahead = 2
	h = ansi.Strip(m.headerLine())
	if !strings.Contains(h, "↑2") {
		t.Fatalf("header lacks ahead count: %q", h)
	}
}

// TestWorkspaceSummaryWhenClean checks the right preview pane shows Workspace Summary when Files is clean.
func TestWorkspaceSummaryWhenClean(t *testing.T) {
	m := newTestModel(t, fakeAgent())
	pump(m, agentTickMsg{})
	resize(m, 200, 60)
	v := plain(m)
	for _, w := range []string{"Workspace Summary", "git + live agent watcher", "Repo", "BRANCH", "Sessions · 1 live · 0 idle", "Fix things", "Keys", "1-6 views"} {
		if !strings.Contains(v, w) {
			t.Fatalf("missing %q in\n%s", w, v)
		}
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
	if v := plain(e); !strings.Contains(v, "no claude sessions for this repo yet") {
		t.Fatalf("missing empty text in\n%s", v)
	}
}

// TestLegacyStatusFocusNormalizes checks that legacy pStatus normalizes cleanly to pFiles.
func TestLegacyStatusFocusNormalizes(t *testing.T) {
	m := newTestModel(t, nil)
	m.focus = pStatus
	resize(m, 80, 24)
	lay := m.layout()
	if len(lay.panels) != 1 || lay.panels[0].id != pSCM {
		t.Fatalf("expected pStatus to render pSCM in layout, got %+v", lay.panels)
	}
	press(m, "j")
	if m.effectiveFocus() != pFiles || m.popup != nil {
		t.Fatalf("unexpected state: focus=%d popup=%v", m.focus, m.popup)
	}
}

// TestStatusCustomContext checks that custom commands respect active panel context.
func TestStatusCustomContext(t *testing.T) {
	cfg := config.Default()
	cfg.CustomCommands = []config.Custom{
		{Key: "Y", Context: "files", Description: "files only", Command: "echo files-only", Output: "log"},
		{Key: "U", Context: "global", Description: "everywhere", Command: "echo everywhere", Output: "log"},
	}
	m := newTestModelOpts(t, nil, Options{Config: cfg})
	press(m, pk(pCommits))
	if cmd := m.key(keyMsgFromString("Y")); cmd != nil {
		t.Fatal("a files command ran from Commits")
	}
	if cmd := m.key(keyMsgFromString("U")); cmd == nil {
		t.Fatal("global command did not run")
	}
}

// TestHeaderOddRepoStates checks REBASING and long branch truncation in header.
func TestHeaderOddRepoStates(t *testing.T) {
	m := workspaceModel(t)
	m.head.Branch = strings.Repeat("a", 50)
	m.head.Ahead = 2
	m.state = git.Rebasing
	resize(m, 100, 24)
	h := ansi.Strip(m.headerLine())
	if !strings.Contains(h, "REBASING") || !strings.Contains(h, "…") {
		t.Fatalf("header %q", h)
	}
	if !strings.Contains(h, "↑2") {
		t.Fatalf("header lacks ↑2: %q", h)
	}
}

// TestDashboardNeverCutsAWord checks the tips and the BRANCH row of the dashboard at every width.
func TestDashboardNeverCutsAWord(t *testing.T) {
	m := newTestModel(t, fakeAgent())
	pump(m, agentTickMsg{})
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", "feat/one-workspace")
	press(m, "R", pk(pFiles))
	m.head.Ahead = 2
	tips := [][]string{
		{"1-6 views", "ctrl+b sidebar", "tab focus", "[ ] sub-views", "Y agent step"},
		{"ctrl+p palette", "/ filter", "+ _ zoom", "? help", "q quit"},
	}
	for w := 30; w <= 130; w++ {
		resize(m, w, 30)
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

// TestDashboardListsFiveSessions checks the cap on the session rows.
func TestDashboardListsFiveSessions(t *testing.T) {
	src := &fakeSource{}
	for i := 0; i < 8; i++ {
		id := "s" + itoa(i)
		src.sessions = append(src.sessions, agent.Session{Runner: "claude", ID: id, Title: "Session " + id, Updated: time.Now().Add(-time.Duration(i) * time.Hour)})
	}
	m := newTestModel(t, src)
	resize(m, 130, 40)
	if v := plain(m); !strings.Contains(v, "+ 3 more") || !strings.Contains(v, "1-6 views") {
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
	resize(m, 130, 40)
	if v := plain(m); !strings.Contains(v, "1 live 1 idle") || !strings.Contains(v, "0 live 1 idle") {
		t.Fatalf("missing the per-runner counts in\n%s", v)
	}
}
