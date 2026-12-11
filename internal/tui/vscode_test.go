package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Decsr/decsr-tui/internal/plugins"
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
