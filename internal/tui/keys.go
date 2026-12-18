package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
)

type binding struct{ key, desc string }

// keyStr is the canonical name of a key press (space is " ").
func keyStr(msg tea.KeyMsg) string {
	s := msg.String()
	if s == "space" {
		return " "
	}
	return s
}

// keyMsgFromString builds the key press that keyStr maps back to s.
func keyMsgFromString(s string) tea.KeyMsg {
	named := map[string]tea.KeyType{
		"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab, "shift+tab": tea.KeyShiftTab,
		"backspace": tea.KeyBackspace, "ctrl+b": tea.KeyCtrlB, "ctrl+c": tea.KeyCtrlC, "ctrl+p": tea.KeyCtrlP,
		"ctrl+g": tea.KeyCtrlG, "ctrl+d": tea.KeyCtrlD, "ctrl+u": tea.KeyCtrlU, "ctrl+j": tea.KeyCtrlJ, "ctrl+k": tea.KeyCtrlK,
		"ctrl+n": tea.KeyCtrlN,
		"up":     tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
	}
	if t, ok := named[s]; ok {
		return tea.KeyMsg{Type: t}
	}
	if s == " " {
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func showKey(k string) string {
	if k == " " {
		return "space"
	}
	return k
}

var globalBindings = []binding{
	{"1 .. 6", "Activity views (Explorer / Search / SCM / Compare / Agents / Plugins)"},
	{"ctrl+b", "toggle Right Sidebar open/closed"},
	{"tab / ← / →", "focus Left Preview ↔ Right Sidebar (or collapse/expand)"},
	{"ctrl+p / :", "open fuzzy Command Palette"},
	{"/", "live inline filter (or edit Search query)"},
	{"+ / _", "cycle zoom (Normal / Half / Full)"},
	{"@", "toggle command log drawer"},
	{"ctrl+d / u", "scroll Left Preview"},
	{"B", "checkout / switch branch"},
	{"y", "copy SHA / path / branch"},
	{"f / p / P", "fetch / pull / push"},
	{"z / Z", "undo / redo (reflog)"},
	{"R", "refresh"},
	{"m", "merge/rebase menu"},
	{"?", "help"},
	{"esc", "back / clear filter / cancel op"},
	{"q", "quit"},
}

// withSecond puts b second in bs.
func withSecond(bs []binding, b binding) []binding {
	out := append([]binding{bs[0], b}, bs[1:]...)
	return out
}

// bindings lists the keys of the focused panel in its current mode.
func (m *Model) bindings() []binding {
	if m.todo != nil {
		return []binding{{"p", "pick"}, {"r", "reword"}, {"s", "squash"}, {"f", "fixup"}, {"d", "drop"}, {"e", "edit"},
			{"ctrl+j", "move down"}, {"ctrl+k", "move up"}, {"enter", "start"}, {"esc", "cancel"}}
	}
	if m.main.stg != nil {
		return []binding{{" ", "stage/unstage"}, {"v", "range"}, {"a", "hunk/line mode"}, {"d", "discard"},
			{"tab", "staged/unstaged"}, {"j", "down"}, {"k", "up"}, {"esc", "back"}}
	}
	if m.mainFocus {
		return []binding{{"j", "scroll down"}, {"k", "scroll up"}, {"G", "bottom"}, {"→ / tab", "sidebar"}, {"esc", "back"}}
	}
	switch m.sidebarPanel() {
	case pExplorer:
		return []binding{{"enter", "fold/preview"}, {".", "hidden files"}, {"e", "edit"}, {"/", "filter"}}
	case pSearch:
		bs := []binding{{"/", "new search"}, {"i", "edit query"}, {"c", "case"}, {"r", "regex"}, {"enter", "focus preview"}, {"e", "edit"}}
		if m.hasSearch() {
			bs = append(bs, binding{"esc", "clear"})
		}
		return bs
	case pCompare:
		return []binding{{"b", "base ref"}, {"t", "target ref"}, {"s", "swap"}, {"enter", "focus diff"}}
	case pPlugins:
		if meta, ok := m.plugins.meta[m.plugins.list.key]; ok && meta.isHeader {
			return []binding{{"enter", "fold/unfold"}, {"/", "filter"}}
		}
		if meta, ok := m.plugins.meta[m.plugins.list.key]; ok && meta.sec == pSecCustom {
			return []binding{{"enter", "run command"}, {"/", "filter"}}
		}
		return []binding{{"enter", "focus preview"}, {"e", "edit file"}, {"/", "filter"}}
	case pSCM:
		if meta, ok := m.scm.meta[m.scm.list.key]; ok && meta.isHeader {
			return []binding{{"enter", "fold/unfold"}, {"j/k", "navigate"}}
		}
	}
	switch m.focus {
	case pFiles:
		bs := []binding{{" ", "stage/unstage"}, {"a", "stage/unstage all"}, {"d", "discard"}, {"enter", "staging view"},
			{"c", "commit"}, {"A", "amend"}, {"s", "stash"}, {"S", "stash options"}, {"e", "edit"}, {"`", "tree/flat"}}
		if f, path, isDir, ok := m.selFile(); ok && !isDir {
			if f.Conflicted {
				bs = withSecond(bs, binding{"r", "resolve conflict"})
			} else if _, marked := m.links.files[path]; marked {
				bs = withSecond(bs, binding{"Y", "agent step"})
			}
		}
		return bs
	case pBranches:
		if d := m.branches.drill; d != nil {
			if d.sub != nil {
				return []binding{{"enter", "scroll diff"}, {"esc", "back"}}
			}
			bs := []binding{{"enter", "files"}, {"C", "copy"}, {"esc", "back"}}
			if c, ok := m.selDrillCommit(); ok {
				if _, marked := m.links.commits[c.Hash]; marked {
					bs = withSecond(bs, binding{"Y", "agent step"})
				}
			}
			return bs
		}
		tabs := binding{"[", "prev tab"}
		switch m.branches.tab {
		case tabRemotes:
			return []binding{{" ", "checkout"}, {"n", "new branch"}, {"d", "delete on remote"}, {"M", "merge into current"},
				{"r", "rebase onto"}, tabs, {"]", "next tab"}, {"enter", "commits"}}
		case tabTags:
			return []binding{{"n", "new tag"}, {"d", "delete"}, {"P", "push tag"}, {" ", "checkout"}, tabs, {"]", "next tab"}, {"enter", "commits"}}
		case tabWorktrees:
			return []binding{{"n", "add"}, {"d", "remove"}, {" ", "switch to"}, {"p", "prune"}, tabs, {"]", "next tab"}, {"enter", "details"}}
		}
		return []binding{{" ", "checkout"}, {"n", "new branch"}, {"d", "delete"}, {"R", "rename"}, {"M", "merge into current"},
			{"r", "rebase onto"}, {"u", "set upstream"}, tabs, {"]", "next tab"}, {"enter", "commits"}}
	case pCommits:
		if m.commits.sub != nil {
			return []binding{{"enter", "scroll diff"}, {"esc", "back"}}
		}
		toggle := binding{"ctrl+g", "all branches"}
		if m.commits.all {
			toggle.desc = "current branch"
		}
		c, sel := m.selCommit()
		_, marked := m.links.commits[c.Hash]
		var bs []binding
		if sel && !m.commits.inHead[c.Hash] {
			bs = []binding{{"enter", "files"}, toggle, {"g", "reset"}, {"C", "copy"}, {"V", "paste"}, {"t", "revert"}, {"esc", "clear copied"}}
		} else {
			bs = []binding{{"enter", "files"}, toggle, {"g", "reset"}, {"A", "amend with staged"}, {"s", "squash"}, {"f", "fixup"},
				{"d", "drop"}, {"r", "reword"}, {"ctrl+j", "move down"}, {"ctrl+k", "move up"}, {"e", "edit"}, {"F", "fixup commit"},
				{"C", "copy"}, {"V", "paste"}, {"t", "revert"}, {"i", "interactive rebase"}, {"esc", "clear copied"}}
		}
		if sel && marked {
			bs = withSecond(bs, binding{"Y", "agent step"})
		}
		return bs
	case pStash:
		return []binding{{" ", "apply"}, {"g", "pop"}, {"d", "drop"}, {"enter", "scroll diff"}}
	case pAgent:
		_, other := m.sessionHome(m.homeSid())
		if m.agents.drill != nil {
			bs := []binding{{"enter", "open"}, {"[", "prev tab"}, {"]", "next tab"}, {"f", "follow"}}
			if p, _, note, ok := m.stepTarget(); ok && note == "" {
				text := "its commit"
				if p == pFiles {
					text = "its file"
				}
				bs = withSecond(bs, binding{"Y", text})
			}
			if other {
				bs = append(bs, binding{"w", "its worktree"})
			}
			return append(bs, binding{"esc", "back"})
		}
		bs := []binding{{"enter", "steps"}, {" ", "fold"}, {"f", "follow"}}
		if other {
			bs = append(bs, binding{"w", "its worktree"})
		}
		return bs
	}
	return nil
}

// key routes a key press.
func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	k := keyStr(msg)
	if k == "ctrl+c" {
		if m.net != nil {
			m.net.cancel()
		}
		m.quit = true
		return nil
	}
	if m.popup != nil {
		return m.popupKey(msg)
	}
	if k == "ctrl+b" {
		m.sidebarOpen = !m.sidebarOpen
		if !m.sidebarOpen {
			m.mainFocus = true
			m.stopInlineFilter(false)
			m.blurSearch()
		} else {
			m.mainFocus = false
		}
		return nil
	}
	if m.filtering {
		return m.inlineFilterKey(msg, k)
	}
	if !m.mainFocus && m.sidebarPanel() == pSearch && m.search.typing {
		if k == "ctrl+p" {
			m.openPalette()
			return nil
		}
		if k == "tab" {
			m.blurSearch()
			m.mainFocus = true
			return nil
		}
		if cmd, ok := m.searchMsgKey(msg); ok {
			return cmd
		}
	}
	switch k {
	case "q":
		if m.net != nil {
			m.net.cancel()
		}
		m.quit = true
		return nil
	case "ctrl+d", "ctrl+u", "pgdown", "pgup":
		m.scrollMain(k)
		return nil
	}
	// a custom command on the key keeps its precedence on a focused panel
	_, custom := m.customFor(k)
	if inPane := m.main.stg != nil || m.todo != nil || m.mainFocus; inPane || !custom {
		switch k {
		case "+":
			m.mode = (m.mode + 1) % (modeFull + 1)
			return nil
		case "_":
			m.mode = (m.mode + modeFull) % (modeFull + 1)
			return nil
		}
	}
	if m.main.stg != nil {
		return m.stagingKey(k)
	}
	if m.todo != nil {
		return m.todoKey(k)
	}
	if m.mainFocus {
		switch k {
		case "tab", "r", "right", "l":
			if k == "r" {
				break
			}
			if m.sidebarOpen {
				m.mainFocus = false
			}
			return nil
		case "1", "2", "3", "4", "5", "6":
			return m.switchActivity(activityView(k[0] - '1'))
		case "ctrl+p", ":", "x":
			m.openPalette()
			return nil
		case "?":
			m.helpPopup()
			return nil
		case "@":
			m.showLog = !m.showLog
			return nil
		case "B":
			m.openBranchPicker()
			return nil
		case "y":
			m.copySelected()
			return nil
		}
		return m.scrollKey(k)
	}
	if cc, ok := m.customFor(k); ok {
		return m.runCustom(cc)
	}
	switch k {
	case "1", "2", "3", "4", "5", "6":
		return m.switchActivity(activityView(k[0] - '1'))
	case "tab":
		m.mainFocus = !m.mainFocus
		return nil
	case "?":
		m.helpPopup()
		return nil
	case "ctrl+p", ":", "x":
		m.openPalette()
		return nil
	case "/":
		if m.sidebarPanel() == pSearch {
			m.startSearch(true)
			return nil
		}
		m.startInlineFilter()
		return nil
	case "@":
		m.showLog = !m.showLog
		return nil
	}
	if cmd, ok := m.panelKey(k); ok {
		return cmd
	}
	if k == "left" || k == "h" {
		if cmd, handled := m.navLeft(); handled {
			return cmd
		}
		if m.branches.drill == nil && m.commits.sub == nil && m.agents.drill == nil {
			m.mainFocus = true
		}
		return nil
	}
	if k == "right" || k == "l" {
		return nil
	}
	return m.globalKey(k)
}

func (m *Model) inlineFilterKey(msg tea.KeyMsg, k string) tea.Cmd {
	switch k {
	case "esc":
		m.stopInlineFilter(true)
		return nil
	case "enter":
		m.stopInlineFilter(false)
		return nil
	case "up", "down", "ctrl+k", "ctrl+j":
		m.stopInlineFilter(false)
		move := "down"
		if k == "up" || k == "ctrl+k" {
			move = "up"
		}
		if cmd, ok := m.panelKey(move); ok {
			return cmd
		}
		return nil
	}
	m.filterIn, _ = m.filterIn.Update(msg)
	m.listOf(m.sidebarPanel()).filter = m.filterIn.Value()
	return nil
}

func (m *Model) navLeft() (tea.Cmd, bool) {
	switch m.effectiveFocus() {
	case pBranches:
		if m.branches.drill != nil {
			if cmd, ok := m.branchDrillKey("esc"); ok {
				return cmd, true
			}
		}
	case pCommits:
		if m.commits.sub != nil {
			m.commits.sub = nil
			return nil, true
		}
	case pAgent:
		if m.agents.drill != nil {
			if cmd, ok := m.drillKey("esc"); ok {
				return cmd, true
			}
		}
	}
	return nil, false
}

func (m *Model) panelKey(k string) (tea.Cmd, bool) {
	switch m.sidebarPanel() {
	case pSCM:
		return m.scmKey(k)
	case pExplorer:
		return m.explorerKey(k)
	case pSearch:
		return m.searchMsgKey(keyMsgFromString(k))
	case pCompare:
		return m.compareKey(k)
	case pPlugins:
		return m.pluginsKey(k)
	case pBranches:
		return m.branchesKey(k)
	case pCommits:
		return m.commitsKey(k)
	case pAgent:
		return m.agentsKey(k)
	}
	return nil, false
}

func (m *Model) globalKey(k string) tea.Cmd {
	switch k {
	case "esc":
		if m.net != nil {
			m.net.cancel()
			return nil
		}
		if m.sidebarPanel() == pSearch && m.hasSearch() {
			m.clearSearch()
			return nil
		}
		if l := m.listOf(m.sidebarPanel()); l.filter != "" {
			l.filter = ""
			m.filterIn.SetValue("")
		}
	case "z":
		return m.undoRedo(false)
	case "Z":
		return m.undoRedo(true)
	case "B":
		m.openBranchPicker()
	case "y":
		m.copySelected()
	case "f":
		return m.startNetRepo("fetch", func(ctx context.Context, r *git.Repo) error { return r.Fetch(ctx) })
	case "p":
		return m.startNetRepo("pull", func(ctx context.Context, r *git.Repo) error { return r.Pull(ctx, false) })
	case "P":
		return m.push()
	case "R":
		m.forgetUnresolved()
		return tea.Batch(m.loadCmd(true), m.sessionsCmd(true), m.relink())
	case "m":
		if m.state != 0 {
			m.stateMenu()
		}
	}
	return nil
}

// undoRedo confirms and runs the reflog undo (or redo).
func (m *Model) undoRedo(redo bool) tea.Cmd {
	name := "Undo"
	target, ok, err := m.repo.UndoTarget()
	if redo {
		name = "Redo"
		target, ok, err = m.repo.RedoTarget()
	}
	if err != nil {
		m.errorPopup(err)
		return nil
	}
	if !ok {
		m.errorPopup(fmt.Errorf("nothing to %s", strings.ToLower(name)))
		return nil
	}
	what := "checkout " + target.Branch
	if target.Kind == "reset" {
		what = "reset to " + shortHash(target.Hash)
		if cs, err := m.repo.Log(target.Hash, 1); err == nil && len(cs) > 0 {
			what += " '" + cs[0].Subject + "'"
		}
	}
	m.confirm(name, fmt.Sprintf("%s: %s\n(reverts %s)", name, what, target.Desc), func() tea.Cmd {
		return m.doRepo(func(r *git.Repo) error {
			if redo {
				return r.Redo()
			}
			return r.Undo()
		})
	})
	return nil
}

func (m *Model) push() tea.Cmd {
	if m.head.Upstream == "" && !m.head.Detached {
		m.confirm("No upstream", fmt.Sprintf("Branch %q has no upstream.\nPush and set upstream to origin/%s?", m.head.Branch, m.head.Branch), func() tea.Cmd {
			return m.startNetRepo("push", func(ctx context.Context, r *git.Repo) error { return r.Push(ctx, false, true) })
		})
		return nil
	}
	return m.startNetRepo("push", func(ctx context.Context, r *git.Repo) error { return r.Push(ctx, false, false) })
}

func (m *Model) stateMenu() {
	name := strings.ToUpper(m.state.String())
	m.popup = newMenu(name, []menuItem{
		{"c", "Continue", func() tea.Cmd { return m.doRepo(func(r *git.Repo) error { return r.Continue() }) }},
		{"a", "Abort", func() tea.Cmd { return m.doRepo(func(r *git.Repo) error { return r.Abort() }) }},
	})
}
