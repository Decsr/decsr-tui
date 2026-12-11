package tui

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

type commitsPanel struct {
	commits []git.Commit
	lanes   []laneRow       // the graph of commits
	limit   int             // custom commit limit (0 uses commitLimit)
	all     bool            // every branch, not only the current one
	listAll bool            // the view the rows were read for
	moving  bool            // a move is running
	wantKey string          // the commit the cursor goes to when a list holds it
	inHead  map[string]bool // the listed commits in the history of HEAD
	list    list
	sub     *commitSub // the files of one commit
}

func (m *Model) commitReadLimit() int {
	if m.commits.limit > 0 {
		return m.commits.limit
	}
	return commitLimit
}

type commitSub struct {
	hash  string
	files []git.ChangedFile
	list  list
}

// commitItems are the rows of the list: the files of an open commit, else the
// commits, with their graph unless the list has a filter.
func (m *Model) commitItems(w int) []item {
	if sub := m.commits.sub; sub != nil {
		return commitFileItems(sub)
	}
	lanes := m.commits.lanes
	if m.commits.list.filter != "" {
		lanes = nil
	}
	rows := m.commitRows(m.commits.commits, lanes, w)
	if len(m.commits.commits) >= m.commitReadLimit() {
		rows = append(rows, item{
			key:    "__load_more__",
			plain:  "+ Load more commits...",
			styled: sDim.Render("+ Load more commits..."),
		})
	}
	return rows
}

func (m *Model) inClip(hash string) int {
	for i, c := range m.clip {
		if c.Hash == hash {
			return i
		}
	}
	return -1
}

// clipAdd copies c, one of the commits in from (the list it is copied from).
// The clipboard is kept oldest first (the order to cherry-pick in) against
// that list; commits copied from another list keep their copy order.
func (m *Model) clipAdd(c git.Commit, from []git.Commit) {
	pos := map[string]int{}
	for i, x := range from {
		pos[x.Hash] = i
	}
	at := len(m.clip)
	for i, x := range m.clip {
		px, okx := pos[x.Hash]
		if okx && px < pos[c.Hash] { // x is newer than c
			at = i
			break
		}
	}
	m.clip = append(m.clip, git.Commit{})
	copy(m.clip[at+1:], m.clip[at:])
	m.clip[at] = c
}

func (m *Model) clipHashes() []string {
	var out []string
	for _, c := range m.clip {
		out = append(out, c.Hash)
	}
	return out
}

// commitMessage is the full message of a commit.
func (m *Model) commitMessage(c git.Commit) string {
	if c.Hash == m.headHash {
		return m.repo.LastCommitMessage()
	}
	out, err := exec.Command("git", "-C", m.repo.Dir, "log", "-1", "--format=%B", c.Hash).Output()
	if err != nil {
		return c.Subject
	}
	return strings.TrimRight(string(out), "\r\n\t ")
}

func (m *Model) hasStaged() bool {
	for _, f := range m.files.files {
		if f.Staged != ' ' && !f.Untracked && !f.Conflicted {
			return true
		}
	}
	return false
}

// moveCommit moves the selected commit one place in the history of HEAD (+1
// down towards older, -1 up). The hash changes, so the command reads where
// the commit landed and the cursor goes there when the log is read again.
// Nothing happens while a move runs or its cursor has not landed.
func (m *Model) moveCommit(c git.Commit, delta int) tea.Cmd {
	p := &m.commits
	if p.moving || p.wantKey != "" {
		return nil
	}
	at, n := -1, 0
	for _, x := range p.commits {
		if !p.inHead[x.Hash] {
			continue
		}
		if x.Hash == c.Hash {
			at = n
		}
		n++
	}
	if at < 0 || at+delta < 0 || at+delta >= n {
		return nil
	}
	p.moving = true
	repo := m.repo
	return func() tea.Msg {
		var err error
		if delta > 0 {
			err = repo.MoveDown(c.Hash)
		} else {
			err = repo.MoveUp(c.Hash)
		}
		hash := ""
		if err == nil {
			if cs, _ := repo.LogGraph("", false, at+delta+1); len(cs) > at+delta {
				hash = cs[at+delta].Hash
			}
		}
		return moveDoneMsg{err, hash}
	}
}

func (m *Model) revertCommit(c git.Commit) {
	if len(c.Parents) < 2 {
		m.confirm("Revert", "Revert "+c.Short+"?\n"+c.Subject, func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Revert(c.Hash) })
		})
		return
	}
	var items []menuItem
	for i, p := range c.Parents {
		n, p := i+1, p
		if len(p) > 7 {
			p = p[:7]
		}
		items = append(items, menuItem{fmt.Sprint(n), fmt.Sprintf("Parent %d (%s)", n, p), func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.RevertMerge(c.Hash, n) })
		}})
	}
	m.popup = newMenu("Revert merge "+c.Short+": keep which parent?", items)
}

func (m *Model) rewordCommit(c git.Commit) {
	m.popup = newCommitInput("Reword "+c.Short, m.commitMessage(c), func(msg string) tea.Cmd {
		if msg == "" {
			return nil
		}
		if c.Hash == m.headHash && !m.hasStaged() {
			return m.doRepo(func(r *git.Repo) error { return r.Commit(msg, true) })
		}
		return m.doRepo(func(r *git.Repo) error { return r.Reword(c.Hash, msg) })
	})
}

func (m *Model) selCommit() (git.Commit, bool) {
	for _, c := range m.commits.commits {
		if c.Hash == m.commits.list.key {
			return c, true
		}
	}
	return git.Commit{}, false
}

func (m *Model) selCommitFile() (git.ChangedFile, bool) {
	if sub := m.commits.sub; sub != nil {
		for _, f := range sub.files {
			if f.Path == sub.list.key {
				return f, true
			}
		}
	}
	return git.ChangedFile{}, false
}

func (m *Model) commitsKey(k string) (tea.Cmd, bool) {
	p := &m.commits
	if p.sub != nil {
		if p.sub.list.navKey(k, m.items(pCommits, 40), 10) {
			return nil, true
		}
		switch k {
		case "esc":
			p.sub = nil
			return nil, true
		case "enter":
			m.mainFocus = true
			return nil, true
		}
		return nil, false
	}
	if p.list.navKey(k, m.items(pCommits, 40), 10) {
		p.wantKey = ""
		return nil, true
	}
	c, ok := m.selCommit()
	if !ok && (len(k) == 1 && strings.Contains("sfdrejiFCtV", k) || k == "ctrl+j" || k == "ctrl+k") {
		return nil, true
	}
	if ok && !p.inHead[c.Hash] {
		switch k {
		case "s", "f", "d", "r", "ctrl+j", "ctrl+k", "e", "F", "i", "A":
			m.say(ui.ResultInfo, c.Short+" is not in the history of "+m.branchName())
			return nil, true
		}
	}
	switch k {
	case "esc":
		if len(m.clip) > 0 {
			m.clip = nil
			return nil, true
		}
	case "s":
		m.confirm("Squash", "Squash "+c.Short+" into its parent?\nBoth messages are kept.", func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.SquashInto(c.Hash) })
		})
		return nil, true
	case "f":
		m.confirm("Fixup", "Fixup "+c.Short+" into its parent?\nThis message is discarded.", func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Fixup(c.Hash) })
		})
		return nil, true
	case "d":
		m.confirm("Drop commit", "Drop "+c.Short+"?\n"+c.Subject, func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Drop(c.Hash) })
		})
		return nil, true
	case "r":
		m.rewordCommit(c)
		return nil, true
	case "ctrl+j":
		return m.moveCommit(c, 1), true
	case "ctrl+k":
		return m.moveCommit(c, -1), true
	case "e":
		return m.doRepo(func(r *git.Repo) error { return r.EditCommit(c.Hash) }), true
	case "F":
		return m.doRepo(func(r *git.Repo) error { return r.FixupInto(c.Hash) }), true
	case "C":
		if i := m.inClip(c.Hash); i >= 0 {
			m.clip = append(m.clip[:i], m.clip[i+1:]...)
		} else {
			m.clipAdd(c, m.commits.commits)
		}
		return nil, true
	case "V":
		if len(m.clip) == 0 {
			return nil, true
		}
		hashes := m.clipHashes()
		m.confirm("Cherry-pick", "Cherry-pick "+plural(len(hashes), "commit", "commits")+" onto "+m.head.Branch+"?", func() tea.Cmd {
			m.clip = nil
			return m.doRepo(func(r *git.Repo) error { return r.CherryPick(hashes...) })
		})
		return nil, true
	case "t":
		m.revertCommit(c)
		return nil, true
	case "i":
		return m.openTodo(c), true
	case "ctrl+g":
		p.all = !p.all
		return m.loadCmd(true), true
	case "L":
		if len(p.commits) >= m.commitReadLimit() {
			p.limit = m.commitReadLimit() + commitLimit
			return m.loadCmd(true), true
		}
		return nil, false
	case "enter":
		if p.list.key == "__load_more__" {
			p.limit = m.commitReadLimit() + commitLimit
			return m.loadCmd(true), true
		}
		if !ok {
			return nil, true
		}
		p.sub = &commitSub{hash: c.Hash}
		return m.commitFilesCmd(c.Hash), true
	case "g":
		if !ok {
			return nil, true
		}
		reset := func(mode string) tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Reset(c.Hash, mode) })
		}
		m.popup = newMenu("Reset to "+c.Short, []menuItem{
			{"s", "Soft (keep index and files)", func() tea.Cmd { return reset("soft") }},
			{"m", "Mixed (keep files)", func() tea.Cmd { return reset("mixed") }},
			{"h", "Hard (discard everything)", func() tea.Cmd {
				m.confirm("Hard reset", "Hard reset to "+c.Short+"?\nUncommitted changes are lost.", func() tea.Cmd { return reset("hard") })
				return nil
			}},
		})
		return nil, true
	case "A":
		if !ok {
			return nil, true
		}
		m.confirm("Amend", "Amend HEAD with the staged changes?", func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Commit("", true) })
		})
		return nil, true
	case "Y":
		if !ok {
			return nil, true
		}
		if r, found := m.links.commits[c.Hash]; ok && found {
			return m.jumpToStep(r), true
		}
	}
	return nil, false
}

// ago formats a time as a short relative age.
func ago(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return itoa(int(d.Minutes())) + "m ago"
	case d < 48*time.Hour:
		return itoa(int(d.Hours())) + "h ago"
	}
	return itoa(int(d.Hours()/24)) + "d ago"
}
