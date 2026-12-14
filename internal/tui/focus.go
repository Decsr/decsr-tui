package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/panes"
)

// paneRunner maps a tmux pane_current_command to a runner name; "" when none.
func paneRunner(cmd string) string {
	switch cmd {
	case "claude", "codex", "opencode", "agy":
		return cmd
	}
	if versionName.MatchString(cmd) {
		return "claude" // macOS: tmux reports the native binary's file name
	}
	return ""
}

var versionName = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// hookSession reads the session id the runner's hook script wrote for pane
// paneID in dir. Only claude and agy have hooks; "" when none, and when the
// file is older than since (a pane id of a previous tmux server); a zero since
// accepts any file.
func hookSession(dir, paneID, runner string, since time.Time) string {
	if runner != "claude" && runner != "agy" {
		return ""
	}
	key := strings.TrimPrefix(paneID, "%")
	if key == "" || strings.Trim(key, "0123456789") != "" {
		return ""
	}
	f := filepath.Join(dir, runner+"-deck-"+key+".session")
	if !since.IsZero() {
		if fi, err := os.Stat(f); err != nil || fi.ModTime().Before(since) {
			return ""
		}
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// paneSession is the session pane p runs: the hook id when set, else the
// newest-Started live session of p's runner whose Cwd is SameDir p.Path and
// whose id is not in gone (equal starts: the greater id). A hook id is used
// only while the pane runs an agent. ok is false when nothing matches.
func paneSession(p panes.Pane, hook string, ss []agent.Session, gone map[string]bool) (id string, ok bool) {
	runner := paneRunner(p.Command)
	if runner == "" {
		return "", false
	}
	if hook != "" {
		return hook, true
	}
	var best *agent.Session
	for i := range ss {
		s := &ss[i]
		if s.Runner != runner || !s.Live || gone[s.ID] || !agent.SameDir(s.Cwd, p.Path) {
			continue
		}
		if best == nil || s.Started.After(best.Started) ||
			(s.Started.Equal(best.Started) && s.ID > best.ID) {
			best = s
		}
	}
	if best == nil {
		return "", false
	}
	return best.ID, true
}

// focusMsg is the result of a pane check.
type focusMsg struct {
	panes []panes.Pane
	hooks map[string]string
	err   error
}

// focusCmd lists the panes and reads their hook files off the UI goroutine.
// It is nil without a lister or while a check is in flight.
func (m *Model) focusCmd() tea.Cmd {
	if m.opts.Panes == nil || m.focusing {
		return nil
	}
	m.focusing = true
	lister, self, dir := m.opts.Panes, m.opts.Pane, m.hookDir
	return func() tea.Msg {
		ps, err := lister.Panes(self)
		if err != nil {
			return focusMsg{err: err}
		}
		hooks := make(map[string]string, len(ps))
		for _, p := range ps {
			hooks[p.ID] = hookSession(dir, p.ID, paneRunner(p.Command), p.ServerStart)
		}
		return focusMsg{panes: ps, hooks: hooks}
	}
}

// applyFocus follows the session of the active pane when the pane, or the
// session in it, changed since the last result.
func (m *Model) applyFocus(msg focusMsg) tea.Cmd {
	if msg.err != nil {
		m.agentPanes = false
		return nil
	}
	for id, prev := range m.paneHooks {
		if prev != "" && msg.hooks[id] == "" {
			m.gone[prev] = true
		}
	}
	m.paneHooks = msg.hooks
	m.agentPanes = false
	for _, p := range msg.panes {
		if p.ID != m.opts.Pane && paneRunner(p.Command) != "" {
			m.agentPanes = true
		}
	}
	for _, p := range msg.panes {
		if !p.Active {
			continue
		}
		if p.ID == m.opts.Pane {
			return nil
		}
		id, ok := paneSession(p, msg.hooks[p.ID], m.store.sessions, m.gone)
		if ok && id == msg.hooks[p.ID] && !m.listed(id) && !m.inRepo(p.Path) {
			return nil // a pane of another repo: its session is never listed here
		}
		if !ok || (p.ID == m.focusPane && id == m.focusSID) {
			return nil
		}
		m.focusPane, m.focusSID = p.ID, id
		return m.followSession(id)
	}
	return nil
}

// listed reports whether session id is in the session list.
func (m *Model) listed(id string) bool {
	_, ok := m.store.session(id)
	return ok
}

// inRepo reports whether path is in the repository or one of its worktrees.
func (m *Model) inRepo(path string) bool {
	if agent.Within(path, m.repo.Dir) {
		return true
	}
	for _, w := range m.worktrees {
		if w.Path != "" && agent.Within(path, w.Path) {
			return true
		}
	}
	return false
}

// followSession pins session id, selects it with follow on and unfolds it. It
// leaves the activity and the focus alone.
func (m *Model) followSession(id string) tea.Cmd {
	m.agents.pin = id
	m.agents.follow = true
	m.agents.drill = nil
	m.store.unfolded[id] = true
	m.agents.list.key = id
	return m.syncAgents()
}
