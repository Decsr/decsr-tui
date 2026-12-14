// Package agy reads Antigravity CLI (agy) sessions read-only.
//
// Sessions are discovered from $AGY_DATA_DIR/conversation_summaries.db or
// ~/.gemini/antigravity-cli/conversation_summaries.db (opened with mode=ro
// and query_only), and activities are tailed from
// brain/<conversation_id>/.system_generated/logs/transcript.jsonl.
//
// No credentials, tokens, or network endpoints are ever accessed.
package agy

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // pure-Go driver, used read-only

	"github.com/Decsr/decsr-tui/internal/agent"
)

const liveWindow = 15 * time.Second

type source struct {
	root string
	mu   sync.Mutex
	db   *sql.DB
}

// New reads from $AGY_DATA_DIR or ~/.gemini/antigravity-cli.
func New() agent.Source {
	dir := os.Getenv("AGY_DATA_DIR")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".gemini", "antigravity-cli")
	}
	return NewWithRoot(dir)
}

// NewWithRoot reads from an explicit antigravity-cli data directory (tests).
func NewWithRoot(dataDir string) agent.Source { return &source{root: dataDir} }

func (s *source) Name() string { return "agy" }

// Close releases the cached database handle. Open files block deleting or
// replacing them on Windows. The source stays usable and reopens on demand.
func (s *source) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

func (s *source) dbPath() string { return filepath.Join(s.root, "conversation_summaries.db") }

func (s *source) transcriptPath(id string) string {
	return filepath.Join(s.root, "brain", id, ".system_generated", "logs", "transcript.jsonl")
}

func (s *source) getDB() (*sql.DB, error) {
	dbPath := s.dbPath()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !agent.IsRegularFile(dbPath) {
		if s.db != nil {
			_ = s.db.Close()
			s.db = nil
		}
		return nil, nil
	}
	if s.db == nil {
		db, err := agent.OpenSQLiteRO(dbPath)
		if err != nil {
			return nil, err
		}
		s.db = db
	}
	return s.db, nil
}

type summaryRow struct {
	id           string
	title        string
	uris         string
	status       string
	notFullyIdle bool
	killed       bool
	parentID     string
	agentName    string
	updated      time.Time
}

func (s *source) querySummaries(where string, args ...any) ([]summaryRow, error) {
	db, err := s.getDB()
	if err != nil || db == nil {
		return nil, err
	}

	const sel = `SELECT conversation_id, COALESCE(title,''), COALESCE(workspace_uris,''),
		COALESCE(status,''), COALESCE(not_fully_idle,0), COALESCE(killed,0), COALESCE(parent_conversation_id,''),
		COALESCE(agent_name,''), COALESCE(last_modified_time,'')
		FROM conversation_summaries `
	rows, err := db.Query(sel+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []summaryRow
	for rows.Next() {
		var r summaryRow
		var idle, killed int
		var modStr string
		if rows.Scan(&r.id, &r.title, &r.uris, &r.status, &idle, &killed, &r.parentID, &r.agentName, &modStr) != nil {
			continue
		}
		r.notFullyIdle = idle != 0
		r.killed = killed != 0
		r.updated = parseTime(modStr)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Stamp lists the ids of the root conversations of repoDir.
func (s *source) Stamp(repoDir string) string {
	rows, err := s.querySummaries(`WHERE COALESCE(parent_conversation_id,'') = ''`)
	if err != nil {
		return ""
	}
	var ids []string
	for _, r := range rows {
		if _, ok := matchWorkspace(r.uris, repoDir); ok {
			ids = append(ids, r.id)
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}

func (s *source) Sessions(repoDir string) ([]agent.Session, error) {
	rows, err := s.querySummaries(`WHERE COALESCE(parent_conversation_id,'') = '' ORDER BY last_modified_time DESC`)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	var out []agent.Session
	for _, r := range rows {
		cwd, ok := matchWorkspace(r.uris, repoDir)
		if !ok {
			continue
		}
		tpath := s.transcriptPath(r.id)
		updated := r.updated
		var mtime time.Time
		if st, err := os.Stat(tpath); err == nil {
			mtime = st.ModTime()
			if mtime.After(updated) {
				updated = mtime
			}
		}
		live := isRunning(r.status, r.notFullyIdle, r.killed) || (!r.killed && !mtime.IsZero() && time.Since(mtime) < liveWindow)
		out = append(out, agent.Session{
			Runner:  "agy",
			ID:      r.id,
			Path:    tpath,
			Title:   r.title,
			Cwd:     cwd,
			Updated: updated,
			Live:    live,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

func (s *source) Open(sess agent.Session) agent.Tracker {
	return &tracker{
		src:  s,
		sess: sess,
		main: newStream(sess.Path, sess.Cwd),
		subs: map[string]*sub{},
	}
}

type sub struct {
	agent.Subagent
	st *stream
}

type tracker struct {
	src   *source
	sess  agent.Session
	main  *stream
	subs  map[string]*sub
	order []string
}

func (t *tracker) Poll() (bool, error) {
	changed := false
	if ch, err := t.main.poll(); err == nil && ch {
		changed = true
	}

	// Refresh live status and title from conversation_summaries.db.
	var dbRunning, dbKilled bool
	if rows, err := t.src.querySummaries(`WHERE conversation_id = ?`, t.sess.ID); err == nil && len(rows) > 0 {
		r := rows[0]
		if r.title != "" && r.title != t.sess.Title {
			t.sess.Title = r.title
			changed = true
		}
		dbKilled = r.killed
		dbRunning = isRunning(r.status, r.notFullyIdle, r.killed)
		if r.updated.After(t.sess.Updated) {
			t.sess.Updated = r.updated
			changed = true
		}
	}

	if t.main.model != "" && t.main.model != t.sess.Model {
		t.sess.Model = t.main.model
		changed = true
	}
	if !t.main.started.IsZero() && t.sess.Started.IsZero() {
		t.sess.Started = t.main.started
		changed = true
	}
	if t.main.mtime.After(t.sess.Updated) {
		t.sess.Updated = t.main.mtime
		changed = true
	}
	if t.sess.Title == "" && t.main.firstPrompt != "" {
		t.sess.Title = truncate(firstLine(t.main.firstPrompt), 80)
		changed = true
	}

	// Discover and poll child subagent conversations.
	if children, err := t.src.querySummaries(`WHERE parent_conversation_id = ? ORDER BY last_modified_time ASC`, t.sess.ID); err == nil {
		for _, c := range children {
			sb, ok := t.subs[c.id]
			if !ok {
				tpath := t.src.transcriptPath(c.id)
				sb = &sub{
					Subagent: agent.Subagent{
						ID:          c.id,
						Type:        c.agentName,
						Description: c.title,
						Path:        tpath,
					},
					st: newStream(tpath, t.sess.Cwd),
				}
				t.subs[c.id] = sb
				t.order = append(t.order, c.id)
				changed = true
			}
			if ch, err := sb.st.poll(); err == nil && ch {
				changed = true
			}
			if c.agentName != "" && sb.Type != c.agentName {
				sb.Type = c.agentName
				changed = true
			}
			if c.title != "" && sb.Description != c.title {
				sb.Description = c.title
				changed = true
			}
			if sb.Description == "" && sb.st.firstPrompt != "" {
				sb.Description = truncate(firstLine(sb.st.firstPrompt), 80)
				changed = true
			}
			if sb.st.model != "" && sb.Model != sb.st.model {
				sb.Model = sb.st.model
				changed = true
			}
			subLive := isRunning(c.status, c.notFullyIdle, c.killed) || (!c.killed && !sb.st.mtime.IsZero() && time.Since(sb.st.mtime) < liveWindow)
			if !subLive && sb.st.finalizeRunning() {
				changed = true
			}
			if sb.Live != subLive {
				sb.Live = subLive
				changed = true
			}
			fin := !subLive
			if sb.Finished != fin {
				sb.Finished = fin
				changed = true
			}
		}
	}

	// Link KindSubagent activities to discovered child subagents in order.
	linked := map[string]bool{}
	for _, a := range t.main.acts {
		if a.Kind == agent.KindSubagent && a.SubagentID != "" {
			linked[a.SubagentID] = true
		}
	}
	for i := range t.main.acts {
		if t.main.acts[i].Kind != agent.KindSubagent || t.main.acts[i].SubagentID != "" {
			continue
		}
		for _, cid := range t.order {
			if !linked[cid] {
				t.main.acts[i].SubagentID = cid
				if sb := t.subs[cid]; sb != nil && sb.ToolUseID == "" {
					sb.ToolUseID = t.main.acts[i].ID
				}
				linked[cid] = true
				changed = true
				break
			}
		}
	}

	live := dbRunning || (!dbKilled && !t.main.mtime.IsZero() && time.Since(t.main.mtime) < liveWindow)
	if !live && t.main.finalizeRunning() {
		changed = true
	}
	for _, sb := range t.subs {
		if sb.Live {
			live = true
			break
		}
	}
	if t.sess.Live != live {
		t.sess.Live = live
		changed = true
	}
	return changed, nil
}

func (t *tracker) Snapshot() agent.Snapshot {
	subs := make([]agent.Subagent, 0, len(t.order))
	for _, id := range t.order {
		sb := t.subs[id]
		s := sb.Subagent
		s.Activities = append([]agent.Activity(nil), sb.st.acts...)
		s.Usage = sb.st.usage
		subs = append(subs, s)
	}
	return agent.Snapshot{
		Session:    t.sess,
		Activities: append([]agent.Activity(nil), t.main.acts...),
		Subagents:  subs,
		Usage:      t.main.usage,
	}
}

func isRunning(status string, notFullyIdle, killed bool) bool {
	if killed {
		return false
	}
	return status == "CASCADE_RUN_STATUS_RUNNING" || notFullyIdle
}

// matchWorkspace parses workspace_uris (a JSON array of file:// URIs) and
// returns the first path matching repoDir.
func matchWorkspace(urisJSON, repoDir string) (string, bool) {
	if strings.TrimSpace(urisJSON) == "" {
		return "", false
	}
	var uris []string
	if json.Unmarshal([]byte(urisJSON), &uris) != nil {
		return "", false
	}
	for _, raw := range uris {
		p := uriToPath(raw)
		if p != "" && agent.SameDir(p, repoDir) {
			return p, true
		}
	}
	return "", false
}

func uriToPath(raw string) string {
	if !strings.HasPrefix(raw, "file://") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return strings.TrimPrefix(raw, "file://")
	}
	p := u.Path
	// file://C:/dir: a writer that skipped the third slash puts the drive in the host.
	if len(u.Host) == 2 && u.Host[1] == ':' {
		p = u.Host + p
	}
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999+00:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
