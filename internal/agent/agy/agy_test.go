package agy

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Decsr/decsr-tui/internal/agent"
)

type summaryFixture struct {
	id, title, status, parentID, agentName string
	uris                                   []string
	notFullyIdle                           bool
	updated                                time.Time
}

func makeDB(t *testing.T, root string, rows []summaryFixture) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE conversation_summaries (
		conversation_id TEXT PRIMARY KEY,
		title TEXT NOT NULL DEFAULT '',
		workspace_uris TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT '',
		not_fully_idle INTEGER NOT NULL DEFAULT 0,
		killed INTEGER NOT NULL DEFAULT 0,
		parent_conversation_id TEXT NOT NULL DEFAULT '',
		agent_name TEXT NOT NULL DEFAULT '',
		last_modified_time TEXT NOT NULL DEFAULT ''
	)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		b, _ := json.Marshal(r.uris)
		idle := 0
		if r.notFullyIdle {
			idle = 1
		}
		_, err := db.Exec(`INSERT INTO conversation_summaries VALUES (?,?,?,?,?,0,?,?,?)`,
			r.id, r.title, string(b), r.status, idle, r.parentID, r.agentName, r.updated.UTC().Format(time.RFC3339Nano))
		if err != nil {
			t.Fatal(err)
		}
	}
}

func writeTranscript(t *testing.T, root, id string, lines []string) string {
	t.Helper()
	p := filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript.jsonl")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	var body string
	for _, l := range lines {
		body += l + "\n"
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func fileURI(p string) string {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(p)}
	return u.String()
}

func TestSessionsMatchingAndLiveStatus(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(t.TempDir(), "My Repo Space")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()

	now := time.Now().Add(-2 * time.Minute)
	makeDB(t, root, []summaryFixture{
		{id: "s-live", title: "Live Task", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_RUNNING", notFullyIdle: true, updated: now},
		{id: "s-idle", title: "Idle Task", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_IDLE", updated: now.Add(-time.Hour)},
		{id: "s-child", title: "Sub", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_IDLE", parentID: "s-live", agentName: "research", updated: now},
		{id: "s-other", title: "Other", uris: []string{fileURI(other)}, status: "CASCADE_RUN_STATUS_IDLE", updated: now},
	})

	src := NewWithRoot(root)
	if src.Name() != "agy" {
		t.Fatalf("Name() = %q, want agy", src.Name())
	}
	ss, err := src.Sessions(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(ss) != 2 {
		t.Fatalf("len(Sessions) = %d, want 2: %+v", len(ss), ss)
	}
	if ss[0].ID != "s-live" || !ss[0].Live || ss[0].Title != "Live Task" || ss[0].Runner != "agy" {
		t.Fatalf("ss[0] = %+v", ss[0])
	}
	if ss[1].ID != "s-idle" || ss[1].Live {
		t.Fatalf("ss[1] = %+v", ss[1])
	}
}

func TestTrackerStreamToolsAndSubagents(t *testing.T) {
	root := t.TempDir()
	repo := t.TempDir()
	now := time.Now()
	filePath := filepath.Join(repo, "main.go")

	makeDB(t, root, []summaryFixture{
		{id: "s1", title: "Add agy", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_RUNNING", notFullyIdle: true, updated: now},
		{id: "sub1", title: "Explore repo", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_IDLE", parentID: "s1", agentName: "research", updated: now},
	})

	editPairs, _ := json.Marshal([]editPair{{Target: "old", Replacement: "new1\nnew2"}})
	editPairsArg, _ := json.Marshal(string(editPairs))
	writeTranscript(t, root, "s1", []string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T06:00:00Z","content":"<USER_REQUEST>\nadd agy watcher\n</USER_REQUEST>"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T06:00:01Z","model":"gemini-4-neon-medium","input_tokens":1000,"cache_read_tokens":500,"output_tokens":80,"thinking":"checking main.go","tool_calls":[{"name":"edit_file","args":{"Path":` + mustQuote(filePath) + `,"Edits":` + string(editPairsArg) + `}},{"name":"invoke_subagent","args":{"Role":"\"Codebase Researcher\"","Prompt":"\"inspect files\""}}]}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"2026-12-10T06:00:02Z","content":"Created At: 2026-12-10T13:00:01+07:00\nApplied 1 edit"}`,
		`{"step_index":3,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"2026-12-10T06:00:05Z","content":"Subagent started"}`,
	})
	writeTranscript(t, root, "sub1", []string{
		`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T06:00:03Z","model":"gemini-4-flash","input_tokens":200,"output_tokens":50,"content":"Found 3 files"}`,
	})

	src := NewWithRoot(root)
	ss, err := src.Sessions(repo)
	if err != nil || len(ss) != 1 {
		t.Fatalf("Sessions = %+v, err=%v", ss, err)
	}
	tr := src.Open(ss[0])
	changed, err := tr.Poll()
	if err != nil || !changed {
		t.Fatalf("Poll changed=%v err=%v", changed, err)
	}
	snap := tr.Snapshot()
	if snap.Session.Model != "gemini-4-neon-medium" {
		t.Fatalf("Model = %q", snap.Session.Model)
	}
	if snap.Usage.Context != 1500 || snap.Usage.Output != 80 {
		t.Fatalf("Usage = %+v", snap.Usage)
	}
	if len(snap.Activities) != 4 {
		t.Fatalf("len(Activities) = %d, want 4: %+v", len(snap.Activities), snap.Activities)
	}
	if snap.Activities[0].Kind != agent.KindUser || snap.Activities[0].Title != "add agy watcher" {
		t.Fatalf("act[0] = %+v", snap.Activities[0])
	}
	if snap.Activities[1].Kind != agent.KindThinking {
		t.Fatalf("act[1] = %+v", snap.Activities[1])
	}
	if snap.Activities[2].Kind != agent.KindEdit || snap.Activities[2].File != filePath || snap.Activities[2].Added != 2 || snap.Activities[2].Removed != 1 || snap.Activities[2].State != agent.StateDone {
		t.Fatalf("act[2] = %+v", snap.Activities[2])
	}
	if snap.Activities[3].Kind != agent.KindSubagent || snap.Activities[3].SubagentID != "sub1" {
		t.Fatalf("act[3] = %+v", snap.Activities[3])
	}
	if len(snap.Subagents) != 1 || snap.Subagents[0].ID != "sub1" || snap.Subagents[0].Type != "research" || len(snap.Subagents[0].Activities) != 1 {
		t.Fatalf("Subagents = %+v", snap.Subagents)
	}
}

func TestTrackerBackgroundRunningDoesNotShiftEdits(t *testing.T) {
	root := t.TempDir()
	repo := t.TempDir()
	filePath := filepath.Join(repo, "app.go")
	makeDB(t, root, []summaryFixture{
		{id: "s-bg", title: "BG test", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_RUNNING", notFullyIdle: true, updated: time.Now()},
	})
	writeTranscript(t, root, "s-bg", []string{
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T06:00:01Z","tool_calls":[{"name":"run_command","args":{"CommandLine":"\"go test ./...\"","WaitMsBeforeAsync":10000}}]}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","status":"RUNNING","created_at":"2026-12-10T06:00:02Z","content":"Running in background"}`,
		`{"step_index":3,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T06:00:03Z","tool_calls":[{"name":"edit_file","args":{"Path":` + mustQuote(filePath) + `,"Target":"\"a\"","Replacement":"\"b\""}}]}`,
		`{"step_index":4,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"2026-12-10T06:00:04Z","content":"Applied 1 edit"}`,
	})
	src := NewWithRoot(root)
	ss, err := src.Sessions(repo)
	if err != nil || len(ss) != 1 {
		t.Fatalf("Sessions = %+v, err=%v", ss, err)
	}
	tr := src.Open(ss[0])
	if _, err := tr.Poll(); err != nil {
		t.Fatal(err)
	}
	snap := tr.Snapshot()
	if len(snap.Activities) != 2 {
		t.Fatalf("len(Activities) = %d, want 2: %+v", len(snap.Activities), snap.Activities)
	}
	if snap.Activities[0].State != agent.StateRunning {
		t.Fatalf("bg cmd state = %v, want running", snap.Activities[0].State)
	}
	if snap.Activities[1].Kind != agent.KindEdit || snap.Activities[1].State != agent.StateDone || snap.Activities[1].File != filePath {
		t.Fatalf("edit act = %+v", snap.Activities[1])
	}
}

func TestTrackerIdleSessionFinalizesStaleRunningTasks(t *testing.T) {
	root := t.TempDir()
	repo := t.TempDir()
	old := time.Now().Add(-5 * time.Minute)
	makeDB(t, root, []summaryFixture{
		{id: "s-done", title: "Finished task", uris: []string{fileURI(repo)}, status: "CASCADE_RUN_STATUS_IDLE", notFullyIdle: false, updated: old},
	})
	tp := writeTranscript(t, root, "s-done", []string{
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T06:00:01Z","tool_calls":[{"name":"run_command","args":{"CommandLine":"\"go test ./...\""}}]}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","status":"RUNNING","created_at":"2026-12-10T06:00:02Z","content":"Running in background"}`,
		`{"step_index":3,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T06:00:05Z","content":"All done."}`,
	})
	_ = os.Chtimes(tp, old, old)

	src := NewWithRoot(root)
	ss, err := src.Sessions(repo)
	if err != nil || len(ss) != 1 {
		t.Fatalf("Sessions = %+v, err=%v", ss, err)
	}
	tr := src.Open(ss[0])
	if _, err := tr.Poll(); err != nil {
		t.Fatal(err)
	}
	snap := tr.Snapshot()
	if snap.Session.Live {
		t.Fatalf("expected closed/idle session Live=false")
	}
	for _, a := range snap.Activities {
		if a.State == agent.StateRunning {
			t.Fatalf("stale running activity remained: %+v", a)
		}
	}
}

func mustQuote(s string) string {
	// Outer JSON string containing JSON-encoded string (matching agy's args map[string]string).
	inner, _ := json.Marshal(s)
	outer, _ := json.Marshal(string(inner))
	return string(outer)
}
