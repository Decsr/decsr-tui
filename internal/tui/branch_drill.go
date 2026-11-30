package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// branchDrill is the commit list of one branch or tag, opened with enter in
// the Branches panel.
type branchDrill struct {
	name    string // as the title shows it
	ref     string // what git is asked for: a full ref name, or the commit of a tag
	commits []git.Commit
	lanes   []laneRow
	list    list
	sub     *commitSub // the files of one commit
}

// branchLogMsg is the log read for an open branchDrill.
type branchLogMsg struct {
	ref     string
	commits []git.Commit
	err     error
}

// tabsWidth is the width of a panel's tab bar.
func tabsWidth(tabs []string) int {
	w := 0
	for i, t := range tabs {
		w += lenW(t) + 2
		if i > 0 {
			w++
		}
	}
	return w
}

// branchLogCmd reads the log of ref for the drill that shows it.
func (m *Model) branchLogCmd(ref string) tea.Cmd {
	repo := m.repo
	return func() tea.Msg {
		cs, err := repo.LogGraph(ref, false, commitLimit)
		return branchLogMsg{ref, cs, err}
	}
}

// openBranchDrill opens the commits of a branch or tag and returns their load.
func (m *Model) openBranchDrill(name, ref string) tea.Cmd {
	m.branches.drill = &branchDrill{name: name, ref: ref}
	return m.branchLogCmd(ref)
}

// reloadBranchDrill reads the log of the open drill again.
func (m *Model) reloadBranchDrill() tea.Cmd {
	if d := m.branches.drill; d != nil {
		return m.branchLogCmd(d.ref)
	}
	return nil
}

// applyBranchLog stores the log of the open drill; a failed read closes it.
func (m *Model) applyBranchLog(msg branchLogMsg) {
	d := m.branches.drill
	if d == nil || d.ref != msg.ref {
		return
	}
	if msg.err != nil {
		m.branches.drill = nil
		m.say(ui.ResultError, d.name+": "+firstLine(msg.err.Error()))
		return
	}
	d.commits, d.lanes = msg.commits, buildLanes(msg.commits)
}

// commitFilesCmd reads the files of a commit.
func (m *Model) commitFilesCmd(hash string) tea.Cmd {
	repo := m.repo
	return func() tea.Msg {
		fs, err := repo.CommitFiles(hash)
		return commitFilesMsg{hash, fs, err}
	}
}

// branchDrillItems are the rows of the open drill: the files of an open
// commit, else the commits, with their graph unless the list has a filter.
func (m *Model) branchDrillItems(w int) []item {
	d := m.branches.drill
	if d.sub != nil {
		return commitFileItems(d.sub)
	}
	lanes := d.lanes
	if d.list.filter != "" {
		lanes = nil
	}
	return m.commitRows(d.commits, lanes, w)
}

// selDrillCommit is the selected commit of the open drill.
func (m *Model) selDrillCommit() (git.Commit, bool) {
	if d := m.branches.drill; d != nil {
		for _, c := range d.commits {
			if c.Hash == d.list.key {
				return c, true
			}
		}
	}
	return git.Commit{}, false
}

// selDrillFile is the selected file of the commit open in the drill.
func (m *Model) selDrillFile() (git.ChangedFile, bool) {
	if d := m.branches.drill; d != nil && d.sub != nil {
		for _, f := range d.sub.files {
			if f.Path == d.sub.list.key {
				return f, true
			}
		}
	}
	return git.ChangedFile{}, false
}

// branchDrillTitle is what the title of the Branches panel adds in a drill.
func (m *Model) branchDrillTitle() string {
	d := m.branches.drill
	t := " › " + truncateOneLine(oneLine(sanitizeText(d.name)), 24)
	if d.sub != nil {
		t += " › " + shortHash(d.sub.hash)
	}
	return t
}

// branchDrillKey handles the keys of the Branches panel while a drill is
// open. The keys of a branch do nothing there.
func (m *Model) branchDrillKey(k string) (tea.Cmd, bool) {
	d := m.branches.drill
	if m.listOf(pBranches).navKey(k, m.items(pBranches, 40), 10) {
		return nil, true
	}
	if k == "P" && m.branches.tab == tabTags {
		return nil, true
	}
	if d.sub != nil {
		switch k {
		case "esc":
			d.sub = nil
			return nil, true
		case "enter":
			m.mainFocus = true
			return nil, true
		case "[", "]":
			return nil, true
		}
		return nil, false
	}
	switch k {
	case "[", "]":
		return nil, true
	case "esc":
		m.branches.drill = nil
		return nil, true
	case "enter":
		c, ok := m.selDrillCommit()
		if !ok {
			return nil, true
		}
		d.sub = &commitSub{hash: c.Hash}
		return m.commitFilesCmd(c.Hash), true
	case "Y":
		if c, ok := m.selDrillCommit(); ok {
			if r, found := m.links.commits[c.Hash]; found {
				return m.jumpToStep(r), true
			}
		}
	case "C":
		c, ok := m.selDrillCommit()
		if !ok {
			return nil, true
		}
		if i := m.inClip(c.Hash); i >= 0 {
			m.clip = append(m.clip[:i], m.clip[i+1:]...)
		} else {
			m.clipAdd(c, d.commits)
		}
		return nil, true
	}
	return nil, false
}

// wantBranchDrill is what the main pane shows in a drill: the selected
// commit, or the diff of the selected file in the open commit.
func (m *Model) wantBranchDrill() want {
	d := m.branches.drill
	if d.sub != nil {
		path := ""
		if f, ok := m.selDrillFile(); ok {
			path = f.Path
		}
		return m.wantCommitFile(d.sub.hash, path)
	}
	c, ok := m.selDrillCommit()
	if !ok {
		return want{}
	}
	return m.wantCommitOf(c)
}
