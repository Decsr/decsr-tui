package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
)

const (
	tabLocal = iota
	tabRemotes
	tabTags
	tabWorktrees
	numTabs
)

var tabNames = [numTabs]string{"Local", "Remotes", "Tags", "Worktrees"}

type branchesPanel struct {
	all   []git.Branch
	tab   int
	list  list
	drill *branchDrill // the commits of one branch or tag, when open
}

// setTab switches the tab and restarts the cursor (rows differ per tab).
func (p *branchesPanel) setTab(t int) {
	if t < 0 || t >= numTabs || t == p.tab {
		return
	}
	p.tab = t
	p.list.cur, p.list.off, p.list.key = 0, 0, ""
}

func (m *Model) branchItems(w int) []item {
	if m.branches.drill != nil {
		return m.branchDrillItems(w)
	}
	switch m.branches.tab {
	case tabTags:
		return m.tagItems()
	case tabWorktrees:
		return m.worktreeItems()
	}
	var out []item
	for _, b := range m.branches.all {
		if b.Remote != (m.branches.tab == tabRemotes) || strings.HasSuffix(b.Name, "/HEAD") {
			continue
		}
		mark, name := "  ", oneLine(sanitizeText(b.Name))
		styled := name
		if b.Head {
			mark = "* "
			styled = sGreen.Render(name)
		}
		extra := ""
		if b.Ahead > 0 {
			extra += fmt.Sprintf(" ↑%d", b.Ahead)
		}
		if b.Behind > 0 {
			extra += fmt.Sprintf(" ↓%d", b.Behind)
		}
		out = append(out, item{key: b.Name, plain: mark + name + extra, styled: mark + styled + sYellow.Render(extra)})
	}
	return out
}

func (m *Model) selBranch() (git.Branch, bool) {
	for _, b := range m.branches.all {
		if b.Name == m.branches.list.key && b.Remote == (m.branches.tab == tabRemotes) {
			return b, true
		}
	}
	return git.Branch{}, false
}

func (m *Model) branchesKey(k string) (tea.Cmd, bool) {
	p := &m.branches
	if p.drill != nil {
		return m.branchDrillKey(k)
	}
	if p.list.navKey(k, m.items(pBranches, 40), 10) {
		return nil, true
	}
	switch k {
	case "[":
		p.setTab(p.tab - 1)
		return nil, true
	case "]":
		p.setTab(p.tab + 1)
		return nil, true
	}
	switch p.tab {
	case tabTags:
		return m.tagsKey(k)
	case tabWorktrees:
		return m.worktreesKey(k)
	}
	b, ok := m.selBranch()
	if !ok {
		return nil, k == "enter" || k == " " || k == "n" || k == "d" || k == "R" || k == "M" || k == "r" || k == "u"
	}
	checkoutName := b.Name
	if b.Remote {
		checkoutName = b.Short
	}
	switch k {
	case " ":
		return m.doRepo(func(r *git.Repo) error { return r.Checkout(checkoutName) }), true
	case "n":
		m.popup = newInput("New branch from "+b.Name, "", func(name string) tea.Cmd {
			if name == "" {
				return nil
			}
			return m.doRepo(func(r *git.Repo) error { return r.CreateBranch(name, b.Name, true) })
		})
		return nil, true
	case "d":
		if b.Remote {
			remote, short := b.Name, b.Short
			if i := strings.Index(remote, "/"); i > 0 {
				remote = remote[:i]
			}
			m.confirm("Delete remote branch", "Delete branch "+short+" on "+remote+"?\nThis cannot be undone.", func() tea.Cmd {
				return m.startNetRepo("delete remote branch", func(ctx context.Context, r *git.Repo) error {
					return r.DeleteRemoteBranch(ctx, remote, short)
				})
			})
			return nil, true
		}
		m.confirm("Delete branch", "Delete branch "+b.Name+"?", func() tea.Cmd {
			repo := m.repo
			return func() tea.Msg {
				err := repo.DeleteBranch(b.Name, false)
				if err != nil && strings.Contains(err.Error(), "not fully merged") {
					return forceDeleteMsg{b.Name}
				}
				return actionMsg{err}
			}
		})
		return nil, true
	case "R":
		m.popup = newInput("Rename "+b.Name, b.Name, func(name string) tea.Cmd {
			if name == "" || name == b.Name {
				return nil
			}
			return m.doRepo(func(r *git.Repo) error { return r.RenameBranch(b.Name, name) })
		})
		return nil, true
	case "M":
		m.confirm("Merge", fmt.Sprintf("Merge %s into %s?", b.Name, m.head.Branch), func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Merge(b.Name) })
		})
		return nil, true
	case "r":
		m.confirm("Rebase", fmt.Sprintf("Rebase %s onto %s?", m.head.Branch, b.Name), func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.RebaseOnto(b.Name) })
		})
		return nil, true
	case "u":
		if b.Remote {
			return nil, true
		}
		def := b.Upstream
		if def == "" {
			def = "origin/" + b.Name
		}
		m.popup = newInput("Upstream of "+b.Name, def, func(up string) tea.Cmd {
			if up == "" {
				return nil
			}
			return m.doRepo(func(r *git.Repo) error { return r.SetUpstream(b.Name, up) })
		})
		return nil, true
	case "enter":
		return m.openBranchDrill(b.Name, b.Ref), true
	}
	return nil, false
}

// forceDeleteMsg asks whether to force-delete an unmerged branch.
type forceDeleteMsg struct{ name string }

func (m *Model) branchPickerEntries() []paletteEntry {
	localSet := map[string]bool{}
	for _, b := range m.branches.all {
		if !b.Remote && !strings.HasSuffix(b.Name, "/HEAD") {
			localSet[b.Name] = true
		}
	}

	var out []paletteEntry
	for _, b := range m.branches.all {
		if b.Remote || strings.HasSuffix(b.Name, "/HEAD") {
			continue
		}
		name := b.Name
		var metaParts []string
		if b.Head {
			metaParts = append(metaParts, "current")
		}
		if b.Ahead > 0 {
			metaParts = append(metaParts, fmt.Sprintf("↑%d", b.Ahead))
		}
		if b.Behind > 0 {
			metaParts = append(metaParts, fmt.Sprintf("↓%d", b.Behind))
		}
		meta := strings.Join(metaParts, " ")
		isHead := b.Head
		fn := func() tea.Cmd {
			if isHead {
				return nil
			}
			return m.doRepo(func(r *git.Repo) error { return r.Checkout(name) })
		}
		out = append(out, paletteEntry{
			category: "Local",
			label:    oneLine(sanitizeText(name)),
			key:      meta,
			fn:       fn,
		})
	}

	for _, b := range m.branches.all {
		if !b.Remote || strings.HasSuffix(b.Name, "/HEAD") || localSet[b.Short] {
			continue
		}
		short := b.Short
		out = append(out, paletteEntry{
			category: "Remote",
			label:    oneLine(sanitizeText(b.Name)),
			key:      "",
			fn:       func() tea.Cmd { return m.doRepo(func(r *git.Repo) error { return r.Checkout(short) }) },
		})
	}

	base := m.head.Branch
	if m.head.Detached {
		base = ""
	}
	title := "New branch"
	if base != "" {
		title = "New branch from " + base
	}
	out = append(out, paletteEntry{
		category: "New",
		label:    "+ Create new branch...",
		key:      "n",
		fn: func() tea.Cmd {
			m.popup = newInput(title, "", func(name string) tea.Cmd {
				if name == "" {
					return nil
				}
				return m.doRepo(func(r *git.Repo) error { return r.CreateBranch(name, base, true) })
			})
			return nil
		},
	})
	return out
}

func (m *Model) openBranchPicker() {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = "Filter branches..."
	in.Cursor.SetMode(cursor.CursorStatic)
	in.Focus()
	all := m.branchPickerEntries()
	cur := 0
	if len(all) > 1 && all[0].category == "Local" && strings.HasPrefix(all[0].key, "current") && all[1].category != "New" {
		cur = 1
	}
	m.popup = &popup{
		kind:     pkPalette,
		title:    "Checkout Branch",
		in:       in,
		palette:  all,
		filtered: all,
		cur:      cur,
	}
}
