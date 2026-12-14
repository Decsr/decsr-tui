package tui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/git"
)

// stepRef names the step a mark points to.
type stepRef struct {
	sid, node, act string    // the session, the node (rootID or a subagent), the step
	runner         string    // the runner of the session
	sub            bool      // a subagent's step
	at             time.Time // when the step finished
}

// sessionLinks is what one session recorded: its latest successful edit per
// path of the worktree, and the step of each commit line.
type sessionLinks struct {
	files   map[string]stepRef // by path relative to the worktree, slash separated
	commits map[string]stepRef // by abbreviated hash
}

// links are the marks on screen.
type links struct {
	files   map[string]stepRef // by path in the open worktree
	commits map[string]stepRef // by full commit hash
	forgets int                // how often forgetUnresolved ran
}

// hashesMsg is the answer of ResolveCommits for the hashes asked in dir.
type hashesMsg struct {
	dir   string
	asked []string
	full  map[string]string
	err   error
	// forgets is the count of forgetUnresolved when the lookup was asked.
	forgets int
}

// repoPath is file as a slash-separated path relative to repoDir; a relative
// file is taken from dir, the directory of its step. ok is false for an empty
// path, for a relative path with no dir, for repoDir itself and for a path
// outside repoDir.
func repoPath(file, dir, repoDir string) (path string, ok bool) {
	if file == "" {
		return "", false
	}
	p := file
	if !filepath.IsAbs(p) {
		if dir == "" {
			return "", false
		}
		p = filepath.Join(dir, p)
	}
	rel, err := filepath.Rel(repoDir, filepath.Clean(p))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// scanLinks reads the links of one session from its snapshot.
func scanLinks(snap agent.Snapshot, nodes []wnode, repoDir string) sessionLinks {
	sl := sessionLinks{files: map[string]stepRef{}, commits: map[string]stepRef{}}
	for _, n := range nodes {
		for _, a := range n.acts {
			ref := stepRef{sid: snap.Session.ID, node: n.id, act: a.ID, runner: n.runner, sub: n.id != rootID, at: a.At.Add(a.Duration)}
			switch a.Kind {
			case agent.KindEdit, agent.KindWrite:
				if a.State != agent.StateDone {
					continue
				}
				p, ok := repoPath(a.File, a.Dir, repoDir)
				if !ok {
					continue
				}
				if cur, has := sl.files[p]; !has || !cur.at.After(ref.at) {
					sl.files[p] = ref
				}
			case agent.KindCommand:
				for _, h := range agent.CommitHashes(a) {
					if _, has := sl.commits[h]; !has {
						sl.commits[h] = ref
					}
				}
			}
		}
	}
	return sl
}

// proofReq is one path a proof is asked for.
type proofReq struct {
	path, key, head, old, new string
}

// maxProofBytes is the biggest file the proofs read.
const maxProofBytes = 4 << 20

// relink rebuilds the marks from the scans of the tracked sessions and returns
// the commands that resolve the hashes it does not know yet and prove the file
// marks it has no proof for, or nil. A file is marked only when a proof with
// its current key says ok.
func (m *Model) relink() tea.Cmd {
	for sid := range m.scans {
		if m.store.tracked[sid] == nil {
			delete(m.scans, sid)
		}
	}
	ls := links{files: map[string]stepRef{}, commits: map[string]stepRef{}}
	cand := map[string]stepRef{}
	unknown := map[string]bool{}
	for _, s := range m.store.sessions {
		sc, ok := m.scans[s.ID]
		if !ok {
			continue
		}
		if _, other := m.sessionHome(s.ID); !other {
			for p, r := range sc.files {
				if cur, has := cand[p]; !has || r.at.After(cur.at) {
					cand[p] = r
				}
			}
		}
		for h, r := range sc.commits {
			full, known := m.hashes[h]
			switch {
			case !known:
				unknown[h] = true
			case full != "":
				if _, has := ls.commits[full]; !has {
					ls.commits[full] = r
				}
			}
		}
	}
	var ask []proofReq
	keep := map[string]proof{}
	for _, f := range m.files.files {
		r, ok := cand[f.Path]
		if !ok {
			continue
		}
		key := strings.Join([]string{r.sid, r.node, r.act, m.headHash, statSig(filepath.Join(m.repo.Dir, filepath.FromSlash(f.Path)))}, "\x1f")
		if p, has := m.proofs[f.Path]; has {
			keep[f.Path] = p
			if p.key == key {
				if p.ok {
					ls.files[f.Path] = r
				}
				continue
			}
		}
		req := proofReq{path: f.Path, key: key, head: m.headHash}
		if t := m.store.tracked[r.sid]; t != nil {
			req.old, req.new = stepTexts(t.nodes, r)
		}
		ask = append(ask, req)
	}
	m.proofs = keep
	ls.forgets = m.links.forgets
	m.links = ls
	var cmds []tea.Cmd
	if !m.proving && len(ask) > 0 {
		m.proving = true
		repo := m.repo
		cmds = append(cmds, func() tea.Msg { return proofMsg{dir: repo.Dir, proofs: proveEdits(repo, ask)} })
	}
	if !m.resolving && len(unknown) > 0 {
		asked := make([]string, 0, len(unknown))
		for h := range unknown {
			asked = append(asked, h)
		}
		sort.Strings(asked)
		m.resolving = true
		repo, forgets := m.repo, m.links.forgets
		cmds = append(cmds, func() tea.Msg {
			full, err := repo.ResolveCommits(asked)
			return hashesMsg{dir: repo.Dir, asked: asked, full: full, err: err, forgets: forgets}
		})
	}
	switch len(cmds) {
	case 0:
		return nil
	case 1:
		return cmds[0]
	}
	return tea.Batch(cmds...)
}

// stepTexts are the old and the new text of the step r points to.
func stepTexts(nodes []wnode, r stepRef) (old, new string) {
	for _, n := range nodes {
		if n.id != r.node {
			continue
		}
		for _, a := range n.acts {
			if a.ID == r.act {
				return a.OldText, a.NewText
			}
		}
	}
	return "", ""
}

// proveEdits answers editShows for every path: it reads the file at HEAD and
// in the working tree. A file or a HEAD text over maxProofBytes is not ok.
func proveEdits(repo *git.Repo, reqs []proofReq) map[string]proof {
	out := make(map[string]proof, len(reqs))
	for _, q := range reqs {
		p := proof{key: q.key}
		head, headHas, herr := repo.FileAt(q.head, q.path, maxProofBytes)
		full := filepath.Join(repo.Dir, filepath.FromSlash(q.path))
		work, readable, gone := "", true, false
		if st, err := os.Stat(full); err == nil {
			if st.Size() > maxProofBytes {
				readable = false
			} else if b, err := os.ReadFile(full); err == nil {
				work = string(b)
			} else {
				readable = false
			}
		} else if os.IsNotExist(err) {
			gone = true
		} else {
			readable = false
		}
		if readable && herr == nil {
			p.ok = editShows(q.old, q.new, head, work, headHas, gone)
		}
		out[q.path] = p
	}
	return out
}

// applyProofs stores the answer of proveEdits and rebuilds the marks. An
// answer whose key is no longer the current one is stored as it is: the next
// relink sees the difference and asks again.
func (m *Model) applyProofs(msg proofMsg) tea.Cmd {
	if msg.dir != m.repo.Dir {
		return nil
	}
	m.proving = false
	if m.proofs == nil {
		m.proofs = map[string]proof{}
	}
	for p, v := range msg.proofs {
		m.proofs[p] = v
	}
	return m.relink()
}

// editShows reports whether the uncommitted change of a file holds text of an
// edit. old and new are the texts of the step; head and work the file at HEAD
// and in the working tree; headHas says HEAD has the file, gone that the
// working tree has not. A fragment is a line of a step's text with the space
// at both ends taken off; empty ones do not count. The step shows when a new
// fragment that is not an old one occurs in work and not in head, or an old
// fragment that is not a new one occurs in head and not in work. A step with
// no fragment (a patch that deletes a file) shows when headHas && gone.
func editShows(old, new, head, work string, headHas, gone bool) bool {
	oldF, newF := fragments(old), fragments(new)
	if len(oldF) == 0 && len(newF) == 0 {
		return headHas && gone
	}
	h, w := fileText{text: head}, fileText{text: work}
	for _, f := range newF {
		if !contains(oldF, f) && w.has(f) && !h.has(f) {
			return true
		}
	}
	for _, f := range oldF {
		if !contains(newF, f) && h.has(f) && !w.has(f) {
			return true
		}
	}
	return false
}

// fragments are the lines of text with the space at both ends taken off,
// without the empty ones.
func fragments(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// contains reports whether list has s.
func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// fileText is the text of a file and, built on first use, the set of its
// trimmed lines.
type fileText struct {
	text  string
	lines map[string]bool
}

// has reports whether f occurs in the text: as one of its lines, else as a
// part of the text.
func (t *fileText) has(f string) bool {
	if t.lines == nil {
		t.lines = map[string]bool{}
		for _, l := range fragments(t.text) {
			t.lines[l] = true
		}
	}
	return t.lines[f] || strings.Contains(t.text, f)
}

// proof is the answer for one path.
type proof struct {
	key string // the step, the HEAD commit and the state of the file it was checked for
	ok  bool
}

// proofMsg is the answer of proveEdits for the paths asked in dir.
type proofMsg struct {
	dir    string
	proofs map[string]proof
}

// forgetUnresolved forgets the hashes that did not resolve, so the next relink
// asks for them again. A lookup asked before this call stores no empty value.
func (m *Model) forgetUnresolved() {
	m.links.forgets++
	for h, full := range m.hashes {
		if full == "" {
			delete(m.hashes, h)
		}
	}
}

// applyHashes stores the answer of ResolveCommits: a hash that did not
// resolve is kept as unknown to git, so it is not asked again. After an error
// the hashes stay unasked, so a later relink asks again.
func (m *Model) applyHashes(msg hashesMsg) tea.Cmd {
	if msg.dir != m.repo.Dir {
		return nil
	}
	m.resolving = false
	if msg.err != nil {
		return nil
	}
	if m.hashes == nil {
		m.hashes = map[string]string{}
	}
	for _, h := range msg.asked {
		if full := msg.full[h]; full != "" || msg.forgets == m.links.forgets {
			m.hashes[h] = full
		}
	}
	return m.relink()
}

// markOf is the mark of a step: the runner glyph, or ◈ for a subagent's step,
// in the runner's colour.
func markOf(r stepRef, icons string) string {
	g := "◈"
	if !r.sub {
		g = runnerGlyph(r.runner, icons)
	}
	return lipgloss.NewStyle().Foreground(runnerColor(r.runner)).Render(g)
}
