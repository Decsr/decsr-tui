package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// jumpToStep shows the step of a mark: Agents focused, drilled into its node
// on the Steps tab, the cursor on the step, follow off.
func (m *Model) jumpToStep(r stepRef) tea.Cmd {
	m.activity, m.sidebarOpen = actAgents, true
	m.agentsNew = false
	m.focus, m.mainFocus = pAgent, false
	m.agents.follow = false
	m.store.unfolded[r.sid] = true
	m.openDrill(r.sid, r.node)
	m.agents.drill.steps.key = r.act
	cmd := m.syncAgents()
	m.syncLists()
	return cmd
}

// fileTarget is where Y goes from an edit step of file, taken from dir: the
// Files panel and the path, or the note that says why it can not land. The
// recorded path decides, whatever worktree the session belongs to.
func (m *Model) fileTarget(file, dir string) (panel panelID, key, note string, ok bool) {
	p, in := repoPath(file, dir, m.repo.Dir)
	if !in {
		return pFiles, "", "that file is not in this worktree", true
	}
	for _, f := range m.files.files {
		if f.Path == p {
			return pFiles, p, "", true
		}
	}
	return pFiles, "", tailPath(p, 40) + " has no change in the working tree", true
}

// commitTarget is where Y goes from a command step that printed the commit
// lines in hashes: the last one that resolves and is listed in Commits, or the
// note for the last one. older is the full hash of that last one when it
// resolves and is not listed.
func (m *Model) commitTarget(hashes []string) (panel panelID, key, note, older string, ok bool) {
	if len(hashes) == 0 {
		return 0, "", "", "", false
	}
	for i := len(hashes) - 1; i >= 0; i-- {
		full := m.hashes[hashes[i]]
		if full == "" {
			continue
		}
		for _, c := range m.commits.commits {
			if c.Hash == full {
				return pCommits, full, "", "", true
			}
		}
	}
	last := hashes[len(hashes)-1]
	full, known := m.hashes[last]
	switch {
	case !known:
		note = last + " is still being looked up"
	case full == "":
		note = last + " is not a commit of this repository"
	case m.commits.listAll:
		note = last + " is not among the listed commits"
	default:
		note = last + " is not listed: ctrl+g shows all branches"
	}
	return pCommits, "", note, full, true
}

// stepTarget is where Y goes from the selected row of a drilled node: the
// panel and the key of the row there; or note, the reason it can not land.
// ok is false for a row that links to nothing.
func (m *Model) stepTarget() (panel panelID, key, note string, ok bool) {
	panel, key, note, _, ok = m.stepLanding()
	return panel, key, note, ok
}

// stepLanding is stepTarget with older, the full hash of a commit that
// resolves but is not listed. It never runs git.
func (m *Model) stepLanding() (panel panelID, key, note, older string, ok bool) {
	d := m.agents.drill
	if d == nil {
		return 0, "", "", "", false
	}
	n, found := m.drillNode()
	if !found {
		return 0, "", "", "", false
	}
	sel := m.agents.activeList().key
	if sel == "" {
		return 0, "", "", "", false
	}
	if d.tab == drillFiles {
		var best agent.Activity
		has := false
		for _, a := range m.drillActs() {
			if (a.Kind != agent.KindEdit && a.Kind != agent.KindWrite) || a.State != agent.StateDone || a.File == "" || editPath(a) != sel {
				continue
			}
			if !has || !a.At.Add(a.Duration).Before(best.At.Add(best.Duration)) {
				best, has = a, true
			}
		}
		if !has {
			return 0, "", "", "", false
		}
		panel, key, note, ok = m.fileTarget(best.File, best.Dir)
		return panel, key, note, "", ok
	}
	for _, a := range n.acts {
		if a.ID != sel {
			continue
		}
		switch a.Kind {
		case agent.KindEdit, agent.KindWrite:
			if a.State != agent.StateDone || a.File == "" {
				return 0, "", "", "", false
			}
			panel, key, note, ok = m.fileTarget(a.File, a.Dir)
			return panel, key, note, "", ok
		case agent.KindCommand:
			return m.commitTarget(agent.CommitHashes(a))
		}
	}
	return 0, "", "", "", false
}

// jumpFromStep follows stepTarget: it selects the row there, or says the note.
func (m *Model) jumpFromStep() tea.Cmd {
	panel, key, note, older, ok := m.stepLanding()
	if !ok {
		return nil
	}
	if note != "" {
		if older != "" && m.repo.InHead(older) {
			note = shortHash(older) + " is older than the commits listed"
		}
		m.say(ui.ResultInfo, note)
		return nil
	}
	m.activity, m.sidebarOpen = actSCM, true
	m.focus, m.mainFocus = panel, false
	switch panel {
	case pFiles:
		parts := strings.Split(key, "/")
		for i := 1; i < len(parts); i++ {
			delete(m.files.collapsed, strings.Join(parts[:i], "/"))
		}
		m.files.list.filter = ""
		m.files.list.key = key
		m.scm.collapsed[secChanges] = false
		m.scm.collapsed[secStaged] = false
		for _, f := range m.files.files {
			if f.Path == key {
				if f.Staged != ' ' && !f.Untracked {
					m.scm.list.key = scmKey(secStaged, key)
				} else {
					m.scm.list.key = scmKey(secChanges, key)
				}
				break
			}
		}
	case pCommits:
		m.commits.sub = nil
		m.commits.list.filter = ""
		m.commits.list.key = key
		m.scm.collapsed[secCommits] = false
		m.scm.list.key = scmKey(secCommits, key)
	}
	m.syncLists()
	return nil
}
