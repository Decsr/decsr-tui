package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Decsr/decsr-tui/internal/agent"
)

const repo = "/work/demo"

func setup(t *testing.T) (root string, src agent.Source) {
	t.Helper()
	root = t.TempDir()
	filepath.Walk("testdata/sessions", func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel("testdata/sessions", p)
		dst := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(dst), 0o755)
		data, _ := os.ReadFile(p)
		return os.WriteFile(dst, data, 0o644)
	})
	return root, NewWithRoot(root)
}

func byID(acts []agent.Activity, id string) agent.Activity {
	for _, a := range acts {
		if a.ID == id {
			return a
		}
	}
	return agent.Activity{}
}

func sessionByID(t *testing.T, src agent.Source, id string) agent.Session {
	t.Helper()
	ss, _ := src.Sessions(repo)
	for _, s := range ss {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no session %s", id)
	return agent.Session{}
}

func TestSessionsFilteredByCwd(t *testing.T) {
	root, src := setup(t)
	now := time.Now()
	dir := filepath.Join(root, "2026", "01", "01")
	os.Chtimes(filepath.Join(dir, "rollout-2026-01-01T10-00-00-c1c1.jsonl"), now, now.Add(-time.Hour))
	os.Chtimes(filepath.Join(dir, "rollout-2026-01-01T08-00-00-c3c3.jsonl"), now, now.Add(-3*time.Hour))
	want := 1
	if agent.FoldCase() {
		want = 2
	}
	ss, err := src.Sessions(repo)
	if err != nil || len(ss) != want {
		t.Fatalf("sessions=%v err=%v", ss, err)
	}
	if ss[0].ID != "c1c1" || (want == 2 && ss[1].ID != "c3c3") { // c3c3 matches case-insensitively with a trailing slash, where names fold case
		t.Fatalf("order: %v", ss)
	}
	s := ss[0]
	if s.Runner != "codex" || s.Title != "Fix the bug in x.go" || s.Branch != "main" || s.Model != "gpt-5-codex" || s.Cwd != repo || s.Live {
		t.Fatalf("c1: %+v", s)
	}
	if none, err := src.Sessions("/nope"); err != nil || len(none) != 0 {
		t.Fatalf("no match: %v %v", none, err)
	}
	if _, err := NewWithRoot(filepath.Join(root, "missing")).Sessions(repo); err != nil {
		t.Fatalf("missing root: %v", err)
	}
}

func TestTrackerSnapshot(t *testing.T) {
	_, src := setup(t)
	tr := src.Open(sessionByID(t, src, "c1c1"))
	if changed, err := tr.Poll(); err != nil || !changed {
		t.Fatalf("poll: %v %v", changed, err)
	}
	s := tr.Snapshot()
	var kinds []agent.Kind
	for _, a := range s.Activities {
		kinds = append(kinds, a.Kind)
		if strings.Contains(a.Detail, "environment_context") || strings.Contains(a.Detail, "future") {
			t.Errorf("noise leaked: %+v", a)
		}
	}
	if u := s.Activities[0]; u.Kind != agent.KindUser || u.Title != "Fix the bug in x.go" {
		t.Errorf("user: %+v", u)
	}
	if th := s.Activities[1]; th.Kind != agent.KindThinking || th.Title != "Looking at the code" {
		t.Errorf("thinking: %+v", th)
	}
	c1 := byID(s.Activities, "call_1")
	if c1.Kind != agent.KindCommand || c1.State != agent.StateDone || c1.Title != "go test ./..." ||
		c1.Duration != 2*time.Second || !strings.Contains(c1.Detail, "all passed") || strings.Contains(c1.Detail, "\n\nok") {
		t.Errorf("call_1: %+v", c1)
	}
	if c1.OutAt == 0 || !strings.HasSuffix(c1.Detail[:c1.OutAt], "\n\n") || !strings.HasSuffix(c1.Detail, "all passed") ||
		strings.Contains(c1.Detail[:c1.OutAt], "all passed") || !strings.HasPrefix(c1.Detail, "go test ./...") {
		t.Errorf("call_1 OutAt %d in %q", c1.OutAt, c1.Detail)
	}
	if c4 := byID(s.Activities, "call_4"); c4.OutAt != 0 {
		t.Errorf("call_4 has no result: %+v", c4)
	}
	if c2 := byID(s.Activities, "call_2"); c2.State != agent.StateFailed || !strings.Contains(c2.Detail, "boom") {
		t.Errorf("call_2: %+v", c2)
	}
	px := byID(s.Activities, "call_3#0")
	if px.Kind != agent.KindEdit || px.State != agent.StateDone || px.Removed != 2 || px.Added != 3 ||
		px.OldText != "a\nb" || px.NewText != "A\nB\nC" || px.File != "/work/demo/x.go" || !strings.Contains(px.Title, "x.go") {
		t.Errorf("patch x: %+v", px)
	}
	py := byID(s.Activities, "call_3#1")
	if py.Kind != agent.KindEdit || py.Added != 2 || py.Removed != 0 || py.File != "y.go" || py.State != agent.StateDone {
		t.Errorf("patch y: %+v", py)
	}
	if c4 := byID(s.Activities, "call_4"); c4.State != agent.StateRunning {
		t.Errorf("call_4 should be running: %+v", c4)
	}
	if last := s.Activities[len(s.Activities)-1]; last.Kind != agent.KindMessage || last.Title != "All done" {
		t.Errorf("last: %+v", last)
	}
	if s.Usage != (agent.Usage{Input: 600, Output: 50, CacheRead: 400, Context: 1}) {
		t.Errorf("usage %+v", s.Usage)
	}
	if s.Session.Cwd != repo || s.Session.Model != "gpt-5-codex" {
		t.Errorf("session: %+v", s.Session)
	}
	_ = kinds
}

func TestIncrementalPoll(t *testing.T) {
	root, src := setup(t)
	tr := src.Open(sessionByID(t, src, "c1c1"))
	tr.Poll()
	if changed, _ := tr.Poll(); changed {
		t.Errorf("idle poll reported change")
	}
	path := filepath.Join(root, "2026", "01", "01", "rollout-2026-01-01T10-00-00-c1c1.jsonl")
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	defer f.Close()
	line := `{"timestamp":"2026-01-01T10:01:00.000Z","type":"response_item","payload":{"type":"function_call_output","call_id":"call_4","output":"Exit code: 0\nOutput:\nslept"}}` + "\n"
	f.WriteString(line[:50])
	if _, err := tr.Poll(); err != nil {
		t.Fatal(err)
	}
	if byID(tr.Snapshot().Activities, "call_4").State != agent.StateRunning {
		t.Fatal("partial line must not be applied")
	}
	f.WriteString(line[50:])
	if changed, _ := tr.Poll(); !changed {
		t.Fatal("completed line not seen")
	}
	if byID(tr.Snapshot().Activities, "call_4").State != agent.StateDone {
		t.Fatal("call_4 should be done")
	}
	os.WriteFile(path, []byte(`{"timestamp":"2026-01-01T10:00:00Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"fresh"}]}}`+"\n"), 0o644)
	tr.Poll()
	if a := tr.Snapshot().Activities; len(a) != 1 || a[0].Title != "fresh" {
		t.Errorf("after truncate: %+v", a)
	}
}

func TestCommitStep(t *testing.T) {
	root, src := setup(t)
	path := filepath.Join(root, "2026", "01", "01", "rollout-2026-01-01T10-00-00-c1c1.jsonl")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString(`{"timestamp":"2026-01-01T10:02:00.000Z","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"bash\",\"-lc\",\"git commit -m \\\"x\\\"\"]}","call_id":"call_9"}}` + "\n")
	f.WriteString(`{"timestamp":"2026-01-01T10:02:01.000Z","type":"event_msg","payload":{"type":"exec_command_end","call_id":"call_9","command":["bash","-lc","git commit"],"aggregated_output":"first text","exit_code":0,"status":"completed"}}` + "\n")
	f.WriteString(`{"timestamp":"2026-01-01T10:02:01.100Z","type":"response_item","payload":{"type":"function_call_output","call_id":"call_9","output":"[main eb3ae7a] x"}}` + "\n")
	tr := src.Open(sessionByID(t, src, "c1c1"))
	if _, err := tr.Poll(); err != nil {
		t.Fatal(err)
	}
	g := byID(tr.Snapshot().Activities, "call_9")
	if g.OutAt == 0 || g.Detail[g.OutAt:] != "[main eb3ae7a] x" || g.Detail[:g.OutAt] != "git commit -m \"x\"\n\n" {
		t.Fatalf("call_9: %+v", g)
	}
	if got := agent.CommitHashes(g); len(got) != 1 || got[0] != "eb3ae7a" {
		t.Errorf("hashes %v", got)
	}
}

// dirRollout writes a rollout with the given lines after a session_meta for
// /work/demo and returns the steps the source reads from it.
func dirRollout(t *testing.T, id string, lines ...string) []agent.Activity {
	t.Helper()
	root, src := setup(t)
	body := `{"timestamp":"2026-01-01T11:00:00.000Z","type":"session_meta","payload":{"id":"` + id + `","timestamp":"2026-01-01T11:00:00.000Z","cwd":"/work/demo"}}` + "\n"
	for _, l := range lines {
		body += l + "\n"
	}
	p := filepath.Join(root, "2026", "01", "01", "rollout-2026-01-01T11-00-00-"+id+".jsonl")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	tr := src.Open(sessionByID(t, src, id))
	if _, err := tr.Poll(); err != nil {
		t.Fatal(err)
	}
	return tr.Snapshot().Activities
}

func turnCtx(cwd string) string {
	return `{"timestamp":"2026-01-01T11:00:01.000Z","type":"turn_context","payload":{"cwd":` + strconv.Quote(cwd) + `,"model":"m"}}`
}

func customPatch(callID, file string) string {
	in := "*** Begin Patch\n*** Update File: " + file + "\n@@\n-a\n+b\n*** End Patch"
	return `{"timestamp":"2026-01-01T11:00:02.000Z","type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","call_id":"` + callID + `","input":` + strconv.Quote(in) + `}}`
}

func shellPatch(callID, prefix, workdir string) string {
	script := prefix + "apply_patch <<'EOF'\n*** Begin Patch\n*** Update File: package.json\n@@\n-a\n+b\n*** End Patch\nEOF"
	args := map[string]any{"command": []string{"bash", "-lc", script}}
	if workdir != "" {
		args["workdir"] = workdir
	}
	b, _ := json.Marshal(args)
	return `{"timestamp":"2026-01-01T11:00:02.000Z","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":` + strconv.Quote(string(b)) + `,"call_id":"` + callID + `"}}`
}

func TestPatchDirFromTurnContext(t *testing.T) {
	acts := dirRollout(t, "d1d1", turnCtx("/work/demo/sub"), customPatch("p1", "y.go"))
	if a := byID(acts, "p1"); a.File != "y.go" || a.Dir != "/work/demo/sub" {
		t.Errorf("with turn cwd: %+v", a)
	}
	acts = dirRollout(t, "d2d2", customPatch("p2", "y.go"))
	if a := byID(acts, "p2"); a.File != "y.go" || a.Dir != "/work/demo" {
		t.Errorf("session cwd: %+v", a)
	}
}

func TestPatchDirKeepsEarlierTurn(t *testing.T) {
	acts := dirRollout(t, "d3d3", turnCtx("/work/demo/sub"), customPatch("p1", "y.go"), turnCtx("/work/demo/other"), customPatch("p2", "y.go"))
	if a := byID(acts, "p1"); a.Dir != "/work/demo/sub" {
		t.Errorf("earlier patch: %+v", a)
	}
	if a := byID(acts, "p2"); a.Dir != "/work/demo/other" {
		t.Errorf("later patch: %+v", a)
	}
}

func TestPatchDirFromShellCall(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fixtures hold Unix paths and POSIX shell lines")
	}
	cases := []struct{ name, prefix, workdir, dir string }{
		{"abs workdir", "", "/work/demo/packages/web", "/work/demo/packages/web"},
		{"rel workdir", "", "packages/web", "/work/demo/sub/packages/web"},
		{"no workdir", "", "", "/work/demo/sub"},
		{"cd", "cd packages/web && ", "/work/demo", "/work/demo/packages/web"},
		{"cd quoted", `cd "packages" && `, "/work/demo", "/work/demo/packages"},
		{"cd single quoted", `cd 'packages' && `, "/work/demo", "/work/demo/packages"},
		{"cd abs", "cd /x/y && ", "/work/demo", "/x/y"},
		{"cd space", `cd "my dir" && `, "/work/demo", ""},
		{"cd semicolon", "cd a; ", "/work/demo", ""},
		{"ls and", "ls && ", "/work/demo", ""},
		{"two cd", "cd a && cd b && ", "/work/demo", ""},
		{"cd tilde", "cd ~/x && ", "/work/demo", ""},
		{"cd var", "cd $D && ", "/work/demo", ""},
		{"cd quoted var", `cd "$D" && `, "/work/demo", ""},
		{"cd unbalanced", `cd "a && `, "/work/demo", ""},
		{"cd dash", "cd - && ", "/work/demo", ""},
		{"cd escaped space", `cd a\ b && `, "/work/demo", ""},
		{"cd glob", `cd 'a*' && `, "/work/demo", ""},
		{"cd single quoted path", `cd 'packages/web' && `, "/work/demo", "/work/demo/packages/web"},
		{"cd abs dir", "cd /abs/dir && ", "/work/demo", "/abs/dir"},
		{"bare cd then line", "cd\nfoo && ", "/work/demo", ""},
		{"break before and", "cd foo\n&& ", "/work/demo", ""},
		{"break after and", "cd foo &&\n", "/work/demo", "/work/demo/foo"},
	}
	for i, c := range cases {
		id := "e" + strconv.Itoa(i) + "e" + strconv.Itoa(i)
		acts := dirRollout(t, id, turnCtx("/work/demo/sub"), shellPatch("s1", c.prefix, c.workdir))
		if a := byID(acts, "s1"); a.File != "package.json" || a.Dir != c.dir {
			t.Errorf("%s: want Dir %q, got %+v", c.name, c.dir, a)
		}
	}
}

func TestPatchDirFromCallArguments(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fixtures hold Unix paths and POSIX shell lines")
	}
	script := "apply_patch <<'EOF'\n*** Begin Patch\n*** Update File: package.json\n@@\n-a\n+b\n*** End Patch\nEOF"
	local := func(extra string) string {
		act := `{"type":"exec","command":["bash","-lc",` + strconv.Quote(script) + `]` + extra + `}`
		return `{"timestamp":"2026-01-01T11:00:02.000Z","type":"response_item","payload":{"type":"local_shell_call","call_id":"l1","action":` + act + `}}`
	}
	acts := dirRollout(t, "f1f1", turnCtx("/work/demo/sub"), local(`,"working_directory":"/work/demo/packages/web"`))
	if a := byID(acts, "l1"); a.Dir != "/work/demo/packages/web" {
		t.Errorf("working_directory: %+v", a)
	}
	acts = dirRollout(t, "f2f2", turnCtx("/work/demo/sub"), local(""))
	if a := byID(acts, "l1"); a.Dir != "/work/demo/sub" {
		t.Errorf("no directory: %+v", a)
	}
	b, _ := json.Marshal(map[string]any{"command": []string{"bash", "-lc", script}, "cwd": "/work/demo/tools"})
	fn := `{"timestamp":"2026-01-01T11:00:02.000Z","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":` + strconv.Quote(string(b)) + `,"call_id":"s1"}}`
	acts = dirRollout(t, "f3f3", turnCtx("/work/demo/sub"), fn)
	if a := byID(acts, "s1"); a.Dir != "/work/demo/tools" {
		t.Errorf("cwd: %+v", a)
	}
}

func TestCodexStampNewRolloutToday(t *testing.T) {
	root, src := setup(t)
	fixed := time.Date(2026, 3, 1, 0, 10, 0, 0, time.Local)
	src.(*source).now = func() time.Time { return fixed }
	st := src.(agent.Stamper)
	add := func(day, name string) {
		t.Helper()
		dir := filepath.Join(root, filepath.FromSlash(day))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := st.Stamp(repo)
	if st.Stamp(repo) != before {
		t.Fatal("stamp unstable")
	}
	add("2026/03/01", "rollout-today.jsonl")
	today := st.Stamp(repo)
	if today == before || !strings.Contains(today, "rollout-today.jsonl") {
		t.Fatalf("today: %q -> %q", before, today)
	}
	if st.Stamp(repo) != today {
		t.Fatal("stamp unstable")
	}
	add("2026/02/28", "rollout-yesterday.jsonl")
	yest := st.Stamp(repo)
	if yest == today || !strings.Contains(yest, "rollout-yesterday.jsonl") {
		t.Fatalf("yesterday: %q -> %q", today, yest)
	}
	add("2026/02/27", "rollout-old.jsonl")
	if got := st.Stamp(repo); got != yest {
		t.Fatalf("two days back changed the stamp: %q -> %q", yest, got)
	}
	add("2026/03/02", "rollout-tomorrow.jsonl")
	if got := st.Stamp(repo); got == yest || !strings.Contains(got, "rollout-tomorrow.jsonl") {
		t.Fatalf("tomorrow: %q -> %q", yest, got)
	}
}

func TestCodexSubdirSession(t *testing.T) {
	root, src := setup(t)
	dir := filepath.Join(root, "2026", "01", "02")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"timestamp":"2026-01-02T09:00:00.000Z","type":"session_meta","payload":{"id":"sub1","cwd":` + strconv.Quote(filepath.Join(repo, "sub")) + `}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "rollout-2026-01-02T09-00-00-sub1.jsonl"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	sib := `{"timestamp":"2026-01-02T09:00:00.000Z","type":"session_meta","payload":{"id":"sib1","cwd":` + strconv.Quote(repo+"x") + `}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "rollout-2026-01-02T09-00-00-sib1.jsonl"), []byte(sib), 0o644); err != nil {
		t.Fatal(err)
	}
	ss, err := src.Sessions(repo)
	found := false
	for _, s := range ss {
		found = found || s.ID == "sub1"
		if s.ID == "sib1" {
			t.Fatalf("sibling directory session listed: %v", s)
		}
	}
	if err != nil || !found {
		t.Fatalf("subdir session missing: %v err=%v", ss, err)
	}
}
