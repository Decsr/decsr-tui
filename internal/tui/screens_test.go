package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/ui"
)

func plain(m *Model) string { return ansi.Strip(m.View()) }

func homeModel(t *testing.T, src *fakeSource) *Model {
	t.Helper()
	m := newTestModel(t, src)
	m.screen = scHome
	pump(m, agentTickMsg{})
	return m
}

func TestStallText(t *testing.T) {
	now := time.Now()
	n := wnode{state: "running", last: now.Add(-90 * time.Second)}
	if got := stallText(n, now); got != "no activity for 1m" {
		t.Fatalf("stall = %q", got)
	}
	n.last = now.Add(-59 * time.Second)
	if got := stallText(n, now); got != "" {
		t.Fatalf("not stalled yet: %q", got)
	}
	n.last, n.state = now.Add(-10*time.Minute), "done"
	if got := stallText(n, now); got != "" {
		t.Fatalf("a finished node never stalls: %q", got)
	}
}

func TestCtxLabelAndMeter(t *testing.T) {
	m := newTestModel(t, fakeAgent())
	n := wnode{id: "x", label: "claude", runner: "claude", model: "claude-opus-4", state: "running",
		usage: agent.Usage{Input: 10, Context: 18000}}
	if row := ansi.Strip(m.ctxRow(n, 60)); !strings.Contains(row, "ctx 18k / 200k") || !strings.Contains(row, "█") {
		t.Fatalf("meter row: %q", row)
	}
	n.model = "some-unknown-model"
	if row := ansi.Strip(m.ctxRow(n, 60)); !strings.Contains(row, "ctx 18k") || strings.Contains(row, "/") || strings.ContainsAny(row, "█░") {
		t.Fatalf("the meter must be hidden when the window is unknown: %q", row)
	}
	n.usage.Context = 250000
	n.model = "claude-opus-4"
	if row := ansi.Strip(m.ctxRow(n, 60)); !strings.Contains(row, "/ 1M") {
		t.Fatalf("past 200k means the 1M window: %q", row)
	}
}

func TestHomeOpensAgents(t *testing.T) {
	m := homeModel(t, twoSessions())
	if m.screen != scHome {
		t.Fatal("not on Home")
	}
	v := plain(m)
	for _, want := range []string{"SESSIONS", "REPO", "MENU", "Fix login", "Add tests", "main", "git + live agent watcher"} {
		if !strings.Contains(v, want) {
			t.Errorf("Home lacks %q", want)
		}
	}
	if strings.Contains(strings.Split(v, "\n")[0], "Watch") {
		t.Errorf("the header still names Watch: %q", strings.Split(v, "\n")[0])
	}
	press(m, "down", "enter")
	checkOpenedOld(t, m)
	press(m, "H")
	if m.screen != scHome {
		t.Fatal("H should go Home")
	}
	press(m, "tab", "down", "enter") // the menu: Git
	if m.screen != scGit {
		t.Fatalf("menu Git: screen %d", m.screen)
	}
	press(m, "H", "W")
	if m.screen != scHome {
		t.Fatalf("W is not a screen key: screen %d", m.screen)
	}
}

// checkOpenedOld fails unless the model shows old1 in Agents, unfolded, with follow off.
func checkOpenedOld(t *testing.T, m *Model) {
	t.Helper()
	r, ok := m.agentSel()
	if m.screen != scGit || m.focus != pAgent || !ok || r.key != "old1" || !m.store.unfolded["old1"] || m.agents.follow {
		t.Fatalf("old1 not open in Agents: screen %d focus %d row %q unfolded %v follow %v",
			m.screen, m.focus, r.key, m.store.unfolded["old1"], m.agents.follow)
	}
}

func TestSessionFlagOpensAgents(t *testing.T) {
	m := newTestModelOpts(t, twoSessions(), Options{Session: "old"})
	if m.screen != scGit {
		t.Fatalf("--session should start on Git, got %d", m.screen)
	}
	checkOpenedOld(t, m)
	if m.opts.Session != "" {
		t.Fatal("--session should open once")
	}
	if m2 := newTestModelOpts(t, fakeAgent(), Options{}); m2.screen != scGit {
		t.Fatal("test helper should start on Git")
	}
	m3, _ := New(m.repo.Dir, fakeAgent(), Options{})
	if m3.screen != scHome {
		t.Fatal("default start screen is Home")
	}
}

func TestNoticeAppearsAndExpires(t *testing.T) {
	src := fakeAgent()
	m := newTestModel(t, src)
	now := time.Now()
	m.clock = func() time.Time { return now }
	m.say(ui.ResultOK, "push done")
	if !strings.Contains(strings.Split(plain(m), "\n")[1], "push done") {
		t.Fatalf("notice not under the header:\n%s", plain(m))
	}
	now = now.Add(5 * time.Second)
	if !strings.Contains(plain(m), "push done") {
		t.Fatal("a fading notice is still there")
	}
	now = now.Add(5 * time.Second)
	if strings.Contains(plain(m), "push done") {
		t.Fatal("the notice should be gone")
	}
	pump(m, agentTickMsg{})
	src.snap.Subagents = append(src.snap.Subagents, agent.Subagent{ID: "sa9", Type: "Review"})
	pump(m, agentTickMsg{})
	if !strings.Contains(plain(m), "subagent Review started") {
		t.Fatal("a new subagent should be announced")
	}
	m.errorPopup(errTest("fetch failed: no route"))
	if !strings.Contains(m.noticeLine(), "fetch failed") {
		t.Fatal("an error shows in the notice line too")
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }

func TestScreensFitBothThemes(t *testing.T) {
	for _, theme := range []string{ui.ThemeDark, ui.ThemeLight} {
		t.Run(theme, func(t *testing.T) {
			useTheme(t, theme)
			m := newTestModel(t, fakeAgent())
			writeFile(t, m.repo.Dir, "dir/n.go", "package x\n")
			src := m.src.(*fakeSource)
			src.add(agent.Activity{ID: "e1", Kind: agent.KindEdit, State: agent.StateDone, Title: "Edit x.go", File: "x.go",
				OldText: "a\nb", NewText: "a\nc", Added: 1, Removed: 1, At: time.Now()})
			src.snap.Usage = agent.Usage{Input: 1200, Output: 300, CacheRead: 20000, Context: 21000}
			src.snap.Session.Model = "claude-opus-4"
			m.cfg.Pricing = map[string]config.ModelPrice{"claude-*": {InputPerMTok: 3, OutputPerMTok: 15}}
			press(m, "R")
			pump(m, agentTickMsg{})
			for _, scr := range []string{"H", "G"} {
				press(m, scr)
				checkFits(t, m, "screen "+scr)
				press(m, "?")
				checkFits(t, m, "help "+scr)
				press(m, "esc")
			}
			press(m, "H", "x")
			for _, sz := range viewSizes {
				pump(m, tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
				for _, l := range strings.Split(m.View(), "\n") {
					if lipgloss.Width(l) > sz[0] {
						t.Fatalf("home %v: line too wide", sz)
					}
				}
			}
		})
	}
}
