package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

type scmSection int

const (
	secStaged scmSection = iota
	secChanges
	secCommits
	secBranches
	secStash
	numSCMSections
)

type scmRowMeta struct {
	sec      scmSection
	isHeader bool
	panel    panelID
	childKey string
}

type scmPanel struct {
	collapsed map[scmSection]bool
	list      list
	meta      map[string]scmRowMeta // row key -> metadata
	lastChild map[panelID]string    // tracks backing list key changes
}

func newSCMPanel() scmPanel {
	return scmPanel{
		collapsed: map[scmSection]bool{
			secBranches: true,
			secStash:    true,
		},
		meta:      map[string]scmRowMeta{},
		lastChild: map[panelID]string{},
	}
}

func scmHeaderKey(sec scmSection) string { return fmt.Sprintf("scm:hdr:%d", sec) }

func scmKey(sec scmSection, child string) string { return fmt.Sprintf("scm:%d:%s", sec, child) }

func scmSectionPanel(sec scmSection) panelID {
	switch sec {
	case secCommits:
		return pCommits
	case secBranches:
		return pBranches
	case secStash:
		return pStash
	default:
		return pFiles
	}
}

func (m *Model) scmFileGroups() (staged, unstaged []git.File) {
	for _, f := range m.files.files {
		if f.Staged != ' ' && !f.Untracked {
			staged = append(staged, f)
		}
		if f.Unstaged != ' ' || f.Untracked || f.Conflicted {
			unstaged = append(unstaged, f)
		}
	}
	sort.Slice(staged, func(i, j int) bool { return staged[i].Path < staged[j].Path })
	sort.Slice(unstaged, func(i, j int) bool { return unstaged[i].Path < unstaged[j].Path })
	return staged, unstaged
}

func (m *Model) scmItems(w int) []item {
	p := &m.scm
	if p.collapsed == nil {
		p.collapsed = map[scmSection]bool{secBranches: true, secStash: true}
	}
	p.meta = map[string]scmRowMeta{}

	staged, unstaged := m.scmFileGroups()
	var commits []item
	if m.scm.list.filter != "" {
		commits = m.commitRows(m.commits.commits, nil, max(w-2, 10))
	} else {
		commits = m.commitItems(max(w-2, 10))
	}
	branches := m.branchItems(max(w-2, 10))
	stashes := m.stashItems(max(w-2, 10))

	addHeader := func(sec scmSection, title string, count int) item {
		mark := "▾"
		if p.collapsed[sec] {
			mark = "▸"
		}
		hk := scmHeaderKey(sec)
		p.meta[hk] = scmRowMeta{sec: sec, isHeader: true, panel: scmSectionPanel(sec)}
		plain := fmt.Sprintf("%s %s (%d)", mark, title, count)
		styled := lipgloss.NewStyle().Foreground(ui.Accent).Bold(true).Render(mark) + " " +
			lipgloss.NewStyle().Foreground(ui.Text).Bold(true).Render(title) +
			sDim.Render(fmt.Sprintf(" (%d)", count))
		return item{key: hk, plain: plain, styled: styled}
	}

	var out []item

	// 1. Staged Changes
	if len(staged) > 0 {
		out = append(out, addHeader(secStaged, "STAGED", len(staged)))
		if !p.collapsed[secStaged] {
			for i := range staged {
				it := m.marked(fileRow(&staged[i], "  ", staged[i].Path), staged[i].Path, w)
				rk := scmKey(secStaged, staged[i].Path)
				p.meta[rk] = scmRowMeta{sec: secStaged, panel: pFiles, childKey: staged[i].Path}
				it.key = rk
				out = append(out, it)
			}
		}
	}

	// 2. Unstaged / Untracked Changes
	out = append(out, addHeader(secChanges, "CHANGES", len(unstaged)))
	if !p.collapsed[secChanges] {
		if len(unstaged) == 0 {
			hk := scmKey(secChanges, "")
			p.meta[hk] = scmRowMeta{sec: secChanges, panel: pFiles}
			out = append(out, item{key: hk, plain: "  working tree clean", styled: "  " + sDim.Render("working tree clean")})
		} else {
			for i := range unstaged {
				it := m.marked(fileRow(&unstaged[i], "  ", unstaged[i].Path), unstaged[i].Path, w)
				rk := scmKey(secChanges, unstaged[i].Path)
				p.meta[rk] = scmRowMeta{sec: secChanges, panel: pFiles, childKey: unstaged[i].Path}
				it.key = rk
				out = append(out, it)
			}
		}
	}

	// 3. Commits
	commitTitle := "COMMITS"
	if m.commits.listAll {
		commitTitle += " · all"
	}
	out = append(out, addHeader(secCommits, commitTitle, len(commits)))
	if !p.collapsed[secCommits] {
		for _, c := range commits {
			rk := scmKey(secCommits, c.key)
			p.meta[rk] = scmRowMeta{sec: secCommits, panel: pCommits, childKey: c.key}
			out = append(out, item{key: rk, plain: "  " + c.plain, styled: "  " + c.styled})
		}
	}

	// 4. Branches / Remotes / Tags / Worktrees
	branchTitle := "BRANCHES · " + strings.ToUpper(tabNames[m.branches.tab])
	out = append(out, addHeader(secBranches, branchTitle, len(branches)))
	if !p.collapsed[secBranches] {
		for _, b := range branches {
			rk := scmKey(secBranches, b.key)
			p.meta[rk] = scmRowMeta{sec: secBranches, panel: pBranches, childKey: b.key}
			out = append(out, item{key: rk, plain: "  " + b.plain, styled: "  " + b.styled})
		}
	}

	// 5. Stash
	out = append(out, addHeader(secStash, "STASH", len(stashes)))
	if !p.collapsed[secStash] {
		for _, st := range stashes {
			rk := scmKey(secStash, st.key)
			p.meta[rk] = scmRowMeta{sec: secStash, panel: pStash, childKey: st.key}
			out = append(out, item{key: rk, plain: "  " + st.plain, styled: "  " + st.styled})
		}
	}

	return out
}

// syncSCMActiveChild keeps m.focus and the underlying list selection in sync
// with whichever row is currently highlighted inside the Source Control tree.
func (m *Model) syncSCMActiveChild() {
	meta, ok := m.scm.meta[m.scm.list.key]
	if !ok {
		return
	}
	m.focus = meta.panel
	if meta.isHeader || meta.childKey == "" {
		return
	}
	l := m.listOf(meta.panel)
	if l.key != meta.childKey {
		l.key = meta.childKey
		l.sync(m.items(meta.panel, 40))
		if m.scm.lastChild == nil {
			m.scm.lastChild = map[panelID]string{}
		}
		m.scm.lastChild[meta.panel] = l.key
	}
}

func (m *Model) scmToggleIfHeader(key string) bool {
	meta, ok := m.scm.meta[key]
	if !ok || !meta.isHeader {
		return false
	}
	m.scm.collapsed[meta.sec] = !m.scm.collapsed[meta.sec]
	return true
}

func (m *Model) scmKey(k string) (tea.Cmd, bool) {
	p := &m.scm
	its := m.items(pSCM, 40)
	if p.list.navKey(k, its, 10) {
		m.syncSCMActiveChild()
		return nil, true
	}
	meta := p.meta[p.list.key]
	if meta.isHeader {
		switch k {
		case "enter", " ":
			p.collapsed[meta.sec] = !p.collapsed[meta.sec]
			return nil, true
		case "right", "l":
			if p.collapsed[meta.sec] {
				p.collapsed[meta.sec] = false
				return nil, true
			}
		case "left", "h":
			if !p.collapsed[meta.sec] {
				p.collapsed[meta.sec] = true
				return nil, true
			}
		}
	}
	// Sub-tabs on Branches work inside Source Control even when Branches is active.
	if meta.panel == pBranches && (k == "[" || k == "]") {
		p.collapsed[secBranches] = false
		if k == "[" {
			m.branches.setTab(m.branches.tab - 1)
		} else {
			m.branches.setTab(m.branches.tab + 1)
		}
		m.focus = pBranches
		subIts := m.items(pBranches, 40)
		if len(subIts) > 0 {
			m.branches.list.sync(subIts)
			p.list.key = scmKey(secBranches, m.branches.list.key)
		} else {
			p.list.key = scmHeaderKey(secBranches)
		}
		return nil, true
	}
	m.syncSCMActiveChild()
	switch meta.panel {
	case pCommits:
		return m.commitsKey(k)
	case pBranches:
		return m.branchesKey(k)
	case pStash:
		return m.stashKey(k)
	default:
		return m.filesKey(k)
	}
}

// selectSCMChild selects a backing panel item inside the Source Control accordion
// (opening its section if folded). Used by navigation shortcuts and tests.
func (m *Model) selectSCMChild(p panelID, childKey string) {
	m.activity = actSCM
	m.sidebarOpen = true
	m.focus = p
	sec := secChanges
	switch p {
	case pCommits:
		sec = secCommits
	case pBranches:
		sec = secBranches
	case pStash:
		sec = secStash
	case pFiles:
		for _, f := range m.files.files {
			if f.Path == childKey && f.Staged != ' ' && !f.Untracked {
				sec = secStaged
				break
			}
		}
	}
	m.scm.collapsed[sec] = false
	if p == pFiles {
		staged, unstaged := m.scmFileGroups()
		preferChanges := false
		if curMeta, ok := m.scm.meta[m.scm.list.key]; ok && curMeta.panel == pFiles && curMeta.childKey == childKey && curMeta.sec == secChanges {
			preferChanges = true
		}
		found := false
		if preferChanges {
			for _, f := range unstaged {
				if f.Path == childKey {
					sec = secChanges
					found = true
					break
				}
			}
		}
		if !found {
			for _, f := range staged {
				if f.Path == childKey {
					sec = secStaged
					found = true
					break
				}
			}
		}
		if !found && !preferChanges {
			for _, f := range unstaged {
				if f.Path == childKey {
					sec = secChanges
					found = true
					break
				}
			}
		}
		if !found {
			if len(unstaged) > 0 {
				sec = secChanges
				childKey = unstaged[0].Path
			} else if len(staged) > 0 {
				sec = secStaged
				childKey = staged[0].Path
			} else {
				childKey = ""
			}
		}
	} else if childKey == "" {
		subIts := m.items(p, 40)
		m.listOf(p).sync(subIts)
		childKey = m.listOf(p).key
	}
	if childKey != "" {
		m.scm.list.key = scmKey(sec, childKey)
		m.listOf(p).key = childKey
		if m.scm.lastChild == nil {
			m.scm.lastChild = map[panelID]string{}
		}
		m.scm.lastChild[p] = childKey
	} else {
		m.scm.list.key = scmHeaderKey(sec)
	}
	m.syncLists()
}
