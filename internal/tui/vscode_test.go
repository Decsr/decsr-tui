package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/plugins"
	"github.com/Decsr/decsr-tui/internal/ui"
)

func TestExplorerTreeHiddenToggleAndPreview(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, ".env.example", "PORT=8080\n")
	writeFile(t, m.repo.Dir, "src/main.go", "package main\nfunc main() {}\n")
	press(m, "R", "1")
	drain(m, m.ensureExplorer())
	m.syncLists()
	resize(m, 120, 32)

	// Dotfile hidden by default.
	if strings.Contains(plain(m), ".env.example") {
		t.Fatalf("dotfile should be hidden by default:\n%s", plain(m))
	}
	// Toggle hidden dotfiles with ".".
	drain(m, m.key(keyMsgFromString(".")))
	m.syncLists()
	if !strings.Contains(plain(m), ".env.example") {
		t.Fatalf("dotfile should appear after toggling hidden:\n%s", plain(m))
	}
	// Navigate to main.go and load syntax-highlighted preview.
	m.explorer.list.key = "src/main.go"
	m.syncLists()
	drain(m, m.syncMain())
	if v := plain(m); !strings.Contains(v, "package") || !strings.Contains(v, "func") {
		t.Fatalf("expected syntax-highlighted Go file in preview:\n%s", v)
	}
}

func TestSearchGitGrepAndJumpToLine(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "notes.txt", "alpha\nneedle_match_here\nomega\n")
	gitIn(t, m.repo.Dir, "add", "notes.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add notes")
	press(m, "R", "2")
	resize(m, 120, 32)
	if m.search.typing {
		t.Fatal("switching to Search with 2 must not enter typing mode automatically")
	}
	press(m, "3")
	if m.activity != actSCM || m.search.input.Value() != "" {
		t.Fatalf("pressing 3 from Search should switch to SCM without typing 3: activity=%v val=%q", m.activity, m.search.input.Value())
	}

	press(m, "2", "/")
	typeText(m, "needle_match_here")
	drain(m, m.key(keyMsgFromString("enter")))
	m.syncLists()
	if len(m.search.hits) != 1 || m.search.hits[0].Path != "notes.txt" || m.search.hits[0].Line != 2 {
		t.Fatalf("unexpected grep hits: %+v", m.search.hits)
	}
	drain(m, m.syncMain())
	if v := plain(m); !strings.Contains(v, "notes.txt:2") || !strings.Contains(v, "▶") {
		t.Fatalf("expected matching line marker ▶ in preview:\n%s", v)
	}
}

func TestCompareViewDiffAndSwap(t *testing.T) {
	m := newTestModel(t, nil)
	commitFile(t, m, "cmp.txt", "before\n", "base commit")
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", "feat/cmp")
	commitFile(t, m, "cmp.txt", "after\n", "feat commit")
	press(m, "R")
	drain(m, m.key(keyMsgFromString("4")))
	m.syncLists()
	resize(m, 120, 32)

	if m.compare.base != "main" {
		t.Fatalf("expected default base main, got %q", m.compare.base)
	}
	if len(m.compare.files) != 1 || m.compare.files[0].Path != "cmp.txt" {
		t.Fatalf("unexpected compare files: %+v", m.compare.files)
	}
	drain(m, m.syncMain())
	if v := plain(m); !strings.Contains(v, "after") || !strings.Contains(v, "before") {
		t.Fatalf("expected compare diff in left preview:\n%s", v)
	}
	// Swap target WORKING -> HEAD vs base.
	drain(m, m.key(keyMsgFromString("s")))
	if m.compare.base != "HEAD" || m.compare.target != "main" {
		t.Fatalf("after swap: base=%q target=%q", m.compare.base, m.compare.target)
	}
}

func TestPluginsViewAndSecretRedaction(t *testing.T) {
	tmp := t.TempDir()
	skDir := filepath.Join(tmp, "skills", "tui-design")
	plDir := filepath.Join(tmp, "plugins", "agy-hud")
	mcpFile := filepath.Join(tmp, "mcp_config.json")
	if err := os.MkdirAll(skDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(plDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skDir, "SKILL.md"), []byte("---\nname: tui-design\ndescription: Clean TUIs\n---\n# TUI Design\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plDir, "README.md"), []byte("# AGY HUD\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mcpFile, []byte(`{"mcpServers":{"gh":{"command":"npx","env":{"GH_TOKEN":"super_secret_do_not_show"}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	m := newTestModelOpts(t, nil, Options{
		PluginSources: &plugins.Sources{
			SkillsDirs:    []plugins.SkillDir{{Dir: filepath.Join(tmp, "skills"), Source: "agy"}},
			PluginsDir:    filepath.Join(tmp, "plugins"),
			MCPConfigPath: mcpFile,
		},
	})
	resize(m, 120, 32)
	drain(m, m.key(keyMsgFromString("6")))
	m.syncLists()

	// Select the MCP server child row and inspect left preview.
	m.plugins.list.key = pluginChildKey(pSecMCP, "gh", 0)
	m.syncLists()
	drain(m, m.syncMain())
	v := plain(m)
	if !strings.Contains(v, "GH_TOKEN = <redacted>") || strings.Contains(v, "super_secret_do_not_show") {
		t.Fatalf("MCP redaction failed in preview:\n%s", v)
	}
}

func TestSCMAccordionFoldUnfold(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "dirty.txt", "x\n")
	press(m, "R", "3")
	resize(m, 120, 32)

	// Start on STAGED/CHANGES header or item; collapse CHANGES section via header.
	m.scm.list.key = scmHeaderKey(secChanges)
	m.syncLists()
	press(m, "enter")
	if !m.scm.collapsed[secChanges] {
		t.Fatal("enter on CHANGES header should collapse it")
	}
	press(m, "enter")
	if m.scm.collapsed[secChanges] {
		t.Fatal("second enter on CHANGES header should expand it")
	}
}

func TestGalaxyHeaderStarfieldAndPainting(t *testing.T) {
	t.Cleanup(func() { ui.Apply(ui.ThemeAuto, nil) })
	ui.Apply(ui.ThemeGalaxy, nil)
	m := newTestModel(t, nil)
	resize(m, 120, 32)

	hdr := ansi.Strip(m.headerLine())
	if !strings.Contains(hdr, "DECSR") || !strings.Contains(hdr, "SOURCE CONTROL") {
		t.Fatalf("wide headerLine should show uppercase DECSR and view name: %q", hdr)
	}

	// Narrow mode must keep clickable icon bounds aligned.
	resize(m, 70, 24)
	bounds := narrowActivityBounds(70, iconsUnicode, 0)
	if len(bounds) != int(numActivities) || bounds[actCompare].start <= bounds[actSCM].end {
		t.Fatalf("unexpected narrow activity bounds: %+v", bounds)
	}

	// Starfield logo renders when wide enough.
	empty := strings.Join(m.emptyMain(60, 20), "\n")
	if !strings.Contains(ansi.Strip(empty), "✦") || !strings.Contains(ansi.Strip(empty), "█") {
		t.Fatalf("emptyMain should render starfield and block logo:\n%s", ansi.Strip(empty))
	}

	// Check TrueColor painting directly on view & bar widths.
	orig := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(orig) })

	painted := paintBackground("hi\nthere", 40, 10)
	rows := strings.Split(painted, "\n")
	if len(rows) != 10 {
		t.Fatalf("paintBackground rows = %d, want 10", len(rows))
	}
	for i, r := range rows {
		if got := ansi.StringWidth(r); got != 40 {
			t.Fatalf("row %d width = %d, want 40", i, got)
		}
		if !strings.Contains(r, "48;2;11;20;38") {
			t.Fatalf("row %d missing GalaxyBg SGR sequence: %q", i, r)
		}
	}

	bar := paintBar("DECSR", 30, ui.GalaxyPanelBg)
	if ansi.StringWidth(bar) != 30 {
		t.Fatalf("paintBar width = %d, want 30", ansi.StringWidth(bar))
	}
	if !strings.Contains(bar, "48;2;16;28;54") {
		t.Fatalf("paintBar missing GalaxyPanelBg SGR sequence: %q", bar)
	}
}

func TestTabSwitchRefreshesMainPreview(t *testing.T) {
	now := time.Now()
	sess := agent.Session{Runner: "claude", ID: "s1", Title: "Agent fix", Live: true, Updated: now}
	src := &fakeSource{
		sessions: []agent.Session{sess},
		snaps: map[string]agent.Snapshot{
			"s1": {
				Session: sess,
				Activities: []agent.Activity{
					{ID: "ed1", Kind: agent.KindEdit, State: agent.StateDone, Title: "Edited agent_edit.go", File: "agent_edit.go", OldText: "agent_old\n", NewText: "agent_new\n", Added: 1, Removed: 1, At: now},
				},
			},
		},
	}
	m := newTestModel(t, src)
	commitFile(t, m, "cmp.txt", "before_cmp\n", "base commit")
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", "feat/cmp")
	commitFile(t, m, "cmp.txt", "after_cmp\n", "feat commit")
	resize(m, 140, 36)

	// 1. Visit Compare (tab 4) -> should show cmp.txt diff.
	press(m, "R", "4")
	m.syncLists()
	drain(m, m.syncMain())
	if v := plain(m); !strings.Contains(v, "after_cmp") {
		t.Fatalf("expected Compare preview after opening tab 4:\n%s", v)
	}

	// 2. Switch to Agents (tab 5), expand/drill into the agent edit -> shows agent_new.
	press(m, "5")
	pump(m, agentTickMsg{})
	m.agents.follow = false
	m.syncLists()
	press(m, "enter")
	drain(m, m.syncMain())
	if v := plain(m); !strings.Contains(v, "agent_new") {
		t.Fatalf("expected agent edit preview in tab 5:\n%s", v)
	}

	// 3. Switch back to Compare (tab 4) without changing selection -> must refresh immediately.
	press(m, "4")
	m.syncLists()
	drain(m, m.syncMain())
	v := plain(m)
	if !strings.Contains(v, "after_cmp") || strings.Contains(v, "agent_new") {
		t.Fatalf("tab 4 kept stale tab 5 preview:\n%s", v)
	}
}
