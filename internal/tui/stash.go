package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
)

func (m *Model) stashItems(int) []item {
	var out []item
	for _, s := range m.stashes.stashes {
		t := "{" + itoa(s.Index) + "} " + oneLine(sanitizeText(s.Subject))
		out = append(out, item{key: s.Ref, plain: t, styled: t})
	}
	return out
}

func (m *Model) selStash() (git.Stash, bool) {
	for _, s := range m.stashes.stashes {
		if s.Ref == m.stashes.list.key {
			return s, true
		}
	}
	return git.Stash{}, false
}

type stashPanel struct {
	stashes []git.Stash
	list    list
}

func (m *Model) stashKey(k string) (tea.Cmd, bool) {
	p := &m.stashes
	if p.list.navKey(k, m.items(pStash, 40), 10) {
		return nil, true
	}
	s, ok := m.selStash()
	if !ok {
		return nil, k == " " || k == "g" || k == "d" || k == "enter"
	}
	switch k {
	case " ":
		return m.doRepo(func(r *git.Repo) error { return r.StashApply(s.Index) }), true
	case "g":
		return m.doRepo(func(r *git.Repo) error { return r.StashPop(s.Index) }), true
	case "enter":
		m.mainFocus = true
		return nil, true
	case "d":
		m.confirm("Drop stash", "Drop "+s.Ref+"?\n"+s.Subject, func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.StashDrop(s.Index) })
		})
		return nil, true
	}
	return nil, false
}
