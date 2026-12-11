package tui

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
)

type paletteEntry struct {
	category string
	label    string
	key      string
	fn       func() tea.Cmd
}

// fuzzyMatch matches query as a case-insensitive subsequence of target and
// returns a score favoring prefix, word-boundary, and contiguous hits.
func fuzzyMatch(query, target string) (int, bool) {
	q := []rune(strings.ToLower(strings.TrimSpace(query)))
	if len(q) == 0 {
		return 0, true
	}
	t := []rune(strings.ToLower(target))
	qi := 0
	score := 0
	prevHit := -2
	for ti, tr := range t {
		if qi >= len(q) {
			break
		}
		if tr == q[qi] {
			score += 2
			if ti == 0 {
				score += 20
			} else if isBoundary(t[ti-1]) {
				score += 12
			}
			if ti == prevHit+1 {
				score += 8
			}
			prevHit = ti
			qi++
		}
	}
	if qi < len(q) {
		return 0, false
	}
	return score, true
}

func isBoundary(r rune) bool {
	return r == ' ' || r == '/' || r == '-' || r == '_' || r == ':' || r == '.' || unicode.IsSpace(r)
}

func filterPaletteEntries(all []paletteEntry, query string) []paletteEntry {
	q := strings.TrimSpace(query)
	if q == "" {
		return append([]paletteEntry(nil), all...)
	}
	type scored struct {
		entry paletteEntry
		score int
		idx   int
	}
	var hits []scored
	for i, e := range all {
		sc, ok := fuzzyMatch(q, e.label)
		if !ok {
			sc, ok = fuzzyMatch(q, e.category+" "+e.label+" "+e.key)
			sc -= 4
		}
		if ok {
			hits = append(hits, scored{entry: e, score: sc, idx: i})
		}
	}
	sort.SliceStable(hits, func(a, b int) bool {
		if hits[a].score != hits[b].score {
			return hits[a].score > hits[b].score
		}
		return hits[a].idx < hits[b].idx
	})
	out := make([]paletteEntry, len(hits))
	for i, h := range hits {
		out[i] = h.entry
	}
	return out
}

func (m *Model) paletteEntries() []paletteEntry {
	var out []paletteEntry
	seen := map[string]bool{}
	add := func(cat, label, k string, fn func() tea.Cmd) {
		sig := cat + ":" + label
		if seen[sig] {
			return
		}
		seen[sig] = true
		out = append(out, paletteEntry{category: cat, label: label, key: showKey(k), fn: fn})
	}

	cat := panelNames[m.sidebarPanel()]
	if m.sidebarPanel() == pSCM {
		cat = panelNames[m.effectiveFocus()]
	}
	for _, b := range m.bindings() {
		b := b
		add(cat, b.desc, b.key, func() tea.Cmd {
			return m.key(keyMsgFromString(b.key))
		})
	}
	for _, cc := range m.customHere() {
		cc := cc
		add("Custom", cc.Description, cc.Key, func() tea.Cmd {
			return m.runCustom(cc)
		})
	}

	add("View", "Open Explorer (Workfolder)", "1", func() tea.Cmd { return m.switchActivity(actExplorer) })
	add("View", "Open Search (Find in Files)", "2", func() tea.Cmd { return m.switchActivity(actSearch) })
	add("View", "Open Source Control", "3", func() tea.Cmd { return m.switchActivity(actSCM) })
	add("View", "Open Compare (Ref-to-Ref)", "4", func() tea.Cmd { return m.switchActivity(actCompare) })
	add("View", "Open Agents (Live Sessions)", "5", func() tea.Cmd { return m.switchActivity(actAgents) })
	add("View", "Open Plugins, Skills & MCP", "6", func() tea.Cmd { return m.switchActivity(actPlugins) })
	add("View", "Toggle Right Sidebar", "ctrl+b", func() tea.Cmd {
		m.sidebarOpen = !m.sidebarOpen
		m.mainFocus = !m.sidebarOpen
		return nil
	})
	add("Navigate", "Switch Left Preview / Right Sidebar focus", "tab", func() tea.Cmd { m.mainFocus = !m.mainFocus; return nil })
	if m.sidebarPanel() == pCompare {
		add("Compare", "Pick Base ref", "b", func() tea.Cmd { m.pickCompareRef(false); return nil })
		add("Compare", "Pick Target ref", "t", func() tea.Cmd { m.pickCompareRef(true); return nil })
		add("Compare", "Swap Base and Target refs", "s", func() tea.Cmd { cmd, _ := m.compareKey("s"); return cmd })
	}
	if m.sidebarPanel() == pExplorer {
		add("Explorer", "Toggle hidden dotfiles", ".", func() tea.Cmd { cmd, _ := m.explorerKey("."); return cmd })
	}

	add("Branch", "Checkout / switch branch", "B", func() tea.Cmd { m.openBranchPicker(); return nil })
	if f, path, isDir, ok := m.selFile(); ok && !isDir && f.Conflicted {
		add("Conflict", "Resolve conflict (ours / theirs / both)", "r", func() tea.Cmd { m.openConflictMenu(path); return nil })
	}
	add("Git", "Pull (rebase)", "", func() tea.Cmd {
		return m.startNetRepo("pull --rebase", func(ctx context.Context, r *git.Repo) error { return r.Pull(ctx, true) })
	})
	add("Git", "Push (force with lease)", "", func() tea.Cmd {
		m.confirm("Force push", "Force push with lease?", func() tea.Cmd {
			return m.startNetRepo("push", func(ctx context.Context, r *git.Repo) error { return r.Push(ctx, true, false) })
		})
		return nil
	})
	add("Global", "Copy selected SHA / path / branch", "y", func() tea.Cmd { m.copySelected(); return nil })
	add("Global", "Filter list inline", "/", func() tea.Cmd { m.startInlineFilter(); return nil })
	add("Global", "Toggle command log drawer", "@", func() tea.Cmd { m.showLog = !m.showLog; return nil })
	add("Global", "Cycle zoom mode (Normal/Half/Full)", "+", func() tea.Cmd { m.mode = (m.mode + 1) % (modeFull + 1); return nil })
	add("Global", "Refresh repository & agent sessions", "R", func() tea.Cmd {
		m.forgetUnresolved()
		return tea.Batch(m.loadCmd(true), m.sessionsCmd(true), m.relink())
	})
	add("Global", "Fetch remote", "f", func() tea.Cmd {
		return m.startNetRepo("fetch", func(ctx context.Context, r *git.Repo) error { return r.Fetch(ctx) })
	})
	add("Global", "Pull remote", "p", func() tea.Cmd {
		return m.startNetRepo("pull", func(ctx context.Context, r *git.Repo) error { return r.Pull(ctx, false) })
	})
	add("Global", "Push branch", "P", func() tea.Cmd { return m.push() })
	add("Global", "Undo last git reflog action", "z", func() tea.Cmd { return m.undoRedo(false) })
	add("Global", "Redo last git reflog action", "Z", func() tea.Cmd { return m.undoRedo(true) })
	if m.state != 0 {
		add("Global", "Merge / rebase state menu", "m", func() tea.Cmd { m.stateMenu(); return nil })
	}
	add("Global", "Show all keybindings", "?", func() tea.Cmd { m.helpPopup(); return nil })
	add("Global", "Quit decsr-tui", "q", func() tea.Cmd {
		if m.net != nil {
			m.net.cancel()
		}
		m.quit = true
		return nil
	})

	return out
}

func (m *Model) openPalette() {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = "Type a command or key..."
	in.Cursor.SetMode(cursor.CursorStatic)
	in.Focus()
	all := m.paletteEntries()
	m.popup = &popup{
		kind:     pkPalette,
		title:    "Command Palette",
		in:       in,
		palette:  all,
		filtered: all,
	}
}
