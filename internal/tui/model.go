// Package tui is the terminal UI: one root model that drives the panels.
package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/panes"
	"github.com/Decsr/decsr-tui/internal/plugins"
	"github.com/Decsr/decsr-tui/internal/ui"
)

type panelID int

const (
	pStatus panelID = iota
	pAgent
	pFiles
	pBranches
	pCommits
	pStash
	pSCM
	pExplorer
	pSearch
	pCompare
	pPlugins
	numPanels
)

var panelNames = [numPanels]string{
	"Status", "Agents", "Files", "Branches", "Commits", "Stash",
	"Source Control", "Explorer", "Search", "Compare", "Plugins",
}

// Options are the command line choices.
type Options struct {
	Session       string           // open the session whose id starts with this
	SessionFile   string           // file containing the single active session id to track
	Dock          bool             // compact right-rail Flight Deck mode
	Config        config.Config    // zero value means the defaults
	PluginSources *plugins.Sources // injectable for tests; nil uses DefaultSources
	Pane          string           // own $TMUX_PANE, "" outside tmux
	Panes         panes.Lister     // lists the panes of the own window; nil means none
}

// logBuf is the command log; git commands append from other goroutines.
type logBuf struct {
	mu    sync.Mutex
	lines []string
}

func (l *logBuf) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, sanitizeText(s))
	if len(l.lines) > 200 {
		l.lines = l.lines[len(l.lines)-200:]
	}
}

func (l *logBuf) last(n int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.lines) > n {
		return append([]string(nil), l.lines[len(l.lines)-n:]...)
	}
	return append([]string(nil), l.lines...)
}

type netOp struct {
	name   string
	cancel context.CancelFunc
}

// Model is the root model.
type Model struct {
	repo *git.Repo
	src  agent.Source
	opts Options
	cfg  config.Config

	w, h        int
	activity    activityView
	sidebarOpen bool
	focus       panelID
	mainFocus   bool       // the left preview pane has focus
	mode        screenMode // normal, half or full; kept while the program runs
	userMoved   bool       // true once the user switches view manually

	filtering bool
	filterIn  textinput.Model

	head     git.Head
	state    git.RepoState
	headHash string
	gen      int // bumps whenever git data changed

	scm      scmPanel
	explorer explorerPanel
	search   searchPanel
	compare  comparePanel
	plugins  pluginsPanel

	files    filesPanel
	branches branchesPanel
	commits  commitsPanel
	stashes  stashPanel
	store    *agentStore
	agents   agentsPanel
	main     mainView
	status   list // the Status panel is not a list; this one is never moved

	clip      []git.Commit // the cherry-pick clipboard
	todo      *todoEditor  // the interactive rebase todo editor, when open
	tags      []git.Tag
	worktrees []git.Worktree
	spinning  bool // the 10fps spinner tick is running

	popup   *popup
	log     *logBuf
	showLog bool
	net     *netOp
	spin    spinner.Model
	frame   int
	polls   int
	quit    bool

	where       map[string]git.Worktree // by session id, from the session lists
	listing     bool                    // a session listing is in flight
	started     bool                    // the first session list has been handled
	reopen      string                  // the session to open when the lists of a switched worktree arrive
	dockSession string                  // active session id last read from opts.SessionFile
	others      []agent.Session         // the sessions of the other worktrees, from the last full listing
	partial     int                     // the partial listings since the last full one
	stamp       string                  // the last session stamp seen
	stamped     bool                    // a stamp has been seen
	stamping    bool                    // a stamp check is in flight
	hookDir     string                  // where the hook scripts write the pane session files
	focusPane   string                  // the pane of the last focus result
	focusSID    string                  // the session of the last focus result
	paneHooks   map[string]string       // the last hook id of each pane
	gone        map[string]bool         // hook ids that vanished from their pane
	agentsNew   bool                    // a session started since Agents was last open
	switched    bool                    // the next listing is the first of a new worktree
	focusing    bool                    // a pane check is in flight
	agentPanes  bool                    // the last listing found another pane that runs an agent
	note        notice
	clock       func() time.Time // nil means time.Now; tests set it

	links     links                   // the marks on file rows and commit rows
	scans     map[string]sessionLinks // by session id
	hashes    map[string]string       // abbreviated hash to full hash; "" when it does not resolve
	resolving bool                    // a ResolveCommits is in flight
	proofs    map[string]proof        // by path: the answer of editShows for a candidate mark
	proving   bool                    // a proof command is in flight
}

// New opens the repository at dir.
func New(dir string, src agent.Source, opts Options) (*Model, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return nil, err
	}
	if opts.Config.Refresh.GitSeconds <= 0 {
		opts.Config = config.Default()
	}
	focus := pFiles
	act := actSCM
	if opts.Dock {
		focus = pAgent
		act = actAgents
	}
	fi := textinput.New()
	fi.Prompt = ""
	fi.Cursor.SetMode(cursor.CursorStatic)
	m := &Model{
		repo:        repo,
		src:         src,
		opts:        opts,
		cfg:         opts.Config,
		log:         &logBuf{},
		showLog:     false,
		activity:    act,
		sidebarOpen: true,
		focus:       focus,
		filterIn:    fi,
		scm:         newSCMPanel(),
		explorer:    newExplorerPanel(),
		search:      newSearchPanel(),
		compare:     newComparePanel(),
		plugins:     newPluginsPanel(),
	}
	repo.LogFunc = m.log.add
	m.spin = spinner.New(spinner.WithSpinner(pixelSpinner))
	m.files = filesPanel{tree: true, collapsed: map[string]bool{}}
	m.store = newAgentStore(src)
	m.agents = agentsPanel{follow: true}
	m.hookDir = "/tmp"
	m.paneHooks = map[string]string{}
	m.gone = map[string]bool{}
	return m, nil
}

// ---- messages ----

type (
	statusTickMsg struct{}
	agentTickMsg  struct{}
	stampMsg      struct{ stamp string }
	spinTickMsg   struct{}
	dataMsg       struct {
		dir       string
		full      bool
		all       bool // commits holds every branch
		head      git.Head
		files     []git.File
		state     git.RepoState
		headHash  string
		branches  []git.Branch
		commits   []git.Commit
		stashes   []git.Stash
		tags      []git.Tag
		worktrees []git.Worktree
		err       error
	}
	sessionsMsg struct {
		sessions []agent.Session
		err      error                   // the source could not list them
		dir      string                  // the open directory the listing was made for
		where    map[string]git.Worktree // by session id: the worktree the session runs in
		partial  bool                    // only the open directory was listed
	}
	agentMsg struct {
		id      string
		gen     int // the number of the open that produced it
		changed bool
		snap    agent.Snapshot
		err     error
	}
	mainMsg struct {
		seq        int
		ident, ver string
		secs       []section
	}
	actionMsg struct{ err error }
	// moveDoneMsg ends a commit move: hash is where the moved commit landed.
	moveDoneMsg struct {
		err  error
		hash string
	}
	netDoneMsg struct {
		name      string
		err       error
		cancelled bool
	}
	editorDoneMsg struct{ err error }
	stgMsg        struct {
		path       string
		staged     bool
		text       string
		fromAction bool
		err        error // reading the diff
		actErr     error // applying the patch
	}
	commitFilesMsg struct {
		hash  string
		files []git.ChangedFile
		err   error
	}
)

func (m *Model) tickStatus() tea.Cmd {
	d := time.Duration(m.cfg.Refresh.GitSeconds) * time.Second
	return tea.Tick(d, func(time.Time) tea.Msg { return statusTickMsg{} })
}

func (m *Model) tickAgent() tea.Cmd {
	d := time.Duration(m.cfg.Refresh.AgentMillis) * time.Millisecond
	return tea.Tick(d, func(time.Time) tea.Msg { return agentTickMsg{} })
}

// tickSpin drives the spinner of running agent items at about 10fps.
func tickSpin() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return spinTickMsg{} })
}

// Init starts loading and the poll ticks.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.startup(), m.tickStatus(), m.tickAgent())
}

func (m *Model) startup() tea.Cmd { return tea.Batch(m.loadCmd(true), m.sessionsCmd(true)) }

// loadCmd reads git state; full also reads branches, commits and stashes.
func (m *Model) loadCmd(full bool) tea.Cmd {
	repo, all, limit := m.repo, m.commits.all, m.commitReadLimit()
	return func() tea.Msg {
		var d dataMsg
		d.dir, d.full, d.all = repo.Dir, full, all
		d.head, d.files, d.err = repo.Status()
		if d.err != nil {
			return d
		}
		d.state = repo.State()
		if cs, _ := repo.Log("", 1); len(cs) > 0 {
			d.headHash = cs[0].Hash
		}
		if full {
			d.branches, _ = repo.Branches()
			d.commits, _ = repo.LogGraph("", all, limit)
			d.stashes, _ = repo.Stashes()
			d.tags, _ = repo.Tags()
			d.worktrees, _ = repo.Worktrees()
		}
		return d
	}
}

// stampCmd asks the source, off the UI goroutine, whether the session list of
// the repository or of one of its worktrees may have changed. It is nil when
// the source cannot tell or a check is in flight.
func (m *Model) stampCmd() tea.Cmd {
	st, ok := m.src.(agent.Stamper)
	if !ok || m.stamping {
		return nil
	}
	m.stamping = true
	dirs := []string{m.repo.Dir}
	for _, w := range m.worktrees {
		if w.Bare || w.Path == "" || w.Prunable || agent.SameDir(w.Path, m.repo.Dir) {
			continue
		}
		dirs = append(dirs, w.Path)
	}
	return func() tea.Msg {
		var b strings.Builder
		for _, d := range dirs {
			b.WriteString(st.Stamp(d))
			b.WriteByte('\n')
		}
		return stampMsg{stamp: b.String()}
	}
}

// sessionsCmd lists the sessions, one listing at a time: of every worktree of
// the repository when full, else of the open directory only. It reads only
// what it captured.
func (m *Model) sessionsCmd(full bool) tea.Cmd {
	if m.listing {
		return nil
	}
	m.listing = true
	if full {
		m.partial = 0
	} else {
		m.partial++
	}
	src, repo := m.src, m.repo
	dir := repo.Dir
	var known []git.Worktree // captured: the cmd must not touch the model
	for _, w := range m.worktrees {
		if !w.Bare && w.Path != "" && !w.Prunable {
			known = append(known, w)
		}
	}
	return func() tea.Msg {
		if !full {
			ss, err := src.Sessions(dir)
			msg := sessionsMsg{dir: dir, partial: true, err: err, where: map[string]git.Worktree{}}
			for _, s := range ss {
				home, ok := homeOf(s.Cwd, known)
				if !ok {
					home = git.Worktree{Path: dir}
				}
				msg.where[s.ID] = home
			}
			msg.sessions = ss
			return msg
		}
		wts, _ := repo.Worktrees()
		var list []git.Worktree
		open := false
		for _, w := range wts {
			if w.Bare || w.Path == "" || w.Prunable {
				continue
			}
			open = open || agent.SameDir(w.Path, dir)
			list = append(list, w)
		}
		if !open {
			list = append([]git.Worktree{{Path: dir, Main: len(list) == 0}}, list...)
		}
		msg := sessionsMsg{dir: dir, where: map[string]git.Worktree{}}
		first := map[string]git.Worktree{} // the worktree a session was first listed under
		var all []agent.Session
		for _, w := range list {
			ss, err := src.Sessions(w.Path)
			if err != nil {
				if agent.SameDir(w.Path, dir) {
					msg.err = err
					return msg
				}
				continue
			}
			for _, s := range ss {
				if _, seen := first[s.ID]; seen {
					continue
				}
				first[s.ID] = w
				all = append(all, s)
			}
		}
		for _, s := range all {
			home, ok := homeOf(s.Cwd, list)
			if !ok {
				home = first[s.ID]
			}
			msg.where[s.ID] = home
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].Updated.After(all[j].Updated) })
		msg.sessions = all
		return msg
	}
}

// homeOf is the worktree of wts with the longest path that holds cwd.
func homeOf(cwd string, wts []git.Worktree) (git.Worktree, bool) {
	var best git.Worktree
	found := false
	if cwd == "" {
		return best, false
	}
	for _, w := range wts {
		if agent.Within(cwd, w.Path) && (!found || len(w.Path) > len(best.Path)) {
			best, found = w, true
		}
	}
	return best, found
}

func (m *Model) doRepo(f func(*git.Repo) error) tea.Cmd {
	repo := m.repo
	return func() tea.Msg { return actionMsg{f(repo)} }
}

func (m *Model) startNet(name string, f func(ctx context.Context) error) tea.Cmd {
	if m.net != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.net = &netOp{name, cancel}
	m.log.add(name + " ...")
	run := func() tea.Msg {
		err := f(ctx)
		return netDoneMsg{name: name, err: err, cancelled: ctx.Err() != nil}
	}
	return tea.Batch(run, m.spin.Tick)
}

func (m *Model) startNetRepo(name string, f func(ctx context.Context, r *git.Repo) error) tea.Cmd {
	repo := m.repo
	return m.startNet(name, func(ctx context.Context) error { return f(ctx, repo) })
}

// ---- update ----

// Update handles one message, then keeps the main pane in step.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	if m.quit {
		return m, tea.Quit
	}
	switch msg := msg.(type) {
	case spinner.TickMsg, spinTickMsg:
		return m, cmd
	case tea.MouseMsg:
		if msg.Action == tea.MouseActionMotion {
			return m, cmd
		}
	}
	m.syncLists()
	return m, tea.Batch(cmd, m.syncMain())
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyMsg:
		return m.key(msg)
	case tea.MouseMsg:
		return m.mouse(msg)
	case spinner.TickMsg:
		if m.net != nil {
			var c tea.Cmd
			m.spin, c = m.spin.Update(msg)
			return c
		}
	case statusTickMsg:
		return tea.Batch(m.loadCmd(false), m.tickStatus(), m.sessionsEvery())
	case agentTickMsg:
		if m.refreshSessionFile() {
			return tea.Batch(m.sessionsCmd(false), m.syncAgents(), m.stampCmd(), m.focusCmd(), m.tickAgent())
		}
		return tea.Batch(m.syncAgents(), m.stampCmd(), m.focusCmd(), m.tickAgent())
	case focusMsg:
		m.focusing = false
		return m.applyFocus(msg)
	case stampMsg:
		m.stamping = false
		if m.stamped && msg.stamp != m.stamp {
			c := m.sessionsCmd(true)
			if c == nil { // a listing is in flight: keep the old stamp, so the change is seen again
				return nil
			}
			m.stamp = msg.stamp
			return c
		}
		m.stamp, m.stamped = msg.stamp, true
	case spinTickMsg:
		m.frame++
		if m.store.running() {
			return tickSpin()
		}
		m.spinning = false
	case dataMsg:
		return m.applyData(msg)
	case sessionsMsg:
		if msg.dir != m.repo.Dir { // a listing of a worktree we left
			return nil
		}
		m.listing = false
		if msg.err != nil { // keep the list we have
			return nil
		}
		ss, where := msg.sessions, msg.where
		if msg.partial {
			ss, where = m.mergePartial(ss, where)
		} else {
			m.others = nil
			for _, s := range ss {
				if w, ok := where[s.ID]; ok && !agent.SameDir(w.Path, m.repo.Dir) {
					m.others = append(m.others, s)
				}
			}
		}
		return m.applySessions(ss, where)
	case agentMsg:
		return m.applyAgent(msg)
	case hashesMsg:
		return m.applyHashes(msg)
	case proofMsg:
		return m.applyProofs(msg)
	case customDoneMsg:
		return m.customDone(msg)
	case forceWorktreeMsg:
		m.confirm("Remove worktree", "Worktree "+msg.path+" has changes or is locked.\nRemove it anyway?", func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.RemoveWorktree(msg.path, true) })
		})
	case mainMsg:
		if msg.seq == m.main.seq {
			m.main.apply(msg.ident, msg.ver, msg.secs)
			if strings.HasPrefix(msg.ident, "search:") {
				if h, ok := m.selSearchHit(); ok && h.Line > 5 {
					m.main.scroll = h.Line - 5
				}
			} else if strings.HasPrefix(msg.ident, "exp:") && m.explorer.jumpLine > 5 {
				m.main.scroll = m.explorer.jumpLine - 5
			}
		}
	case actionMsg:
		if msg.err != nil {
			m.errorPopup(msg.err)
		}
		return m.loadCmd(true)
	case moveDoneMsg:
		m.commits.moving = false
		if msg.err != nil {
			m.errorPopup(msg.err)
		} else {
			m.commits.wantKey = msg.hash
		}
		return m.loadCmd(true)
	case netDoneMsg:
		return m.netDone(msg)
	case editorDoneMsg:
		if msg.err != nil {
			m.errorPopup(msg.err)
		}
		return m.loadCmd(true)
	case stgMsg:
		return m.applyStg(msg)
	case forceDeleteMsg:
		m.confirm("Delete branch", "Branch "+msg.name+" is not fully merged.\nDelete it anyway?", func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.DeleteBranch(msg.name, true) })
		})
	case commitFilesMsg:
		if msg.err == nil && m.commits.sub != nil && m.commits.sub.hash == msg.hash {
			m.commits.sub.files = msg.files
		}
		if d := m.branches.drill; msg.err == nil && d != nil && d.sub != nil && d.sub.hash == msg.hash {
			d.sub.files = msg.files
		}
	case branchLogMsg:
		m.applyBranchLog(msg)
	case explorerMsg:
		m.applyExplorer(msg)
	case searchMsg:
		m.applySearch(msg)
	case compareFilesMsg:
		m.applyCompareFiles(msg)
	case pluginsMsg:
		m.applyPlugins(msg)
	case linkOpenMsg:
		if msg.err != nil {
			m.say(ui.ResultError, "Cannot open link: "+oneLine(msg.err.Error()))
		} else {
			m.say(ui.ResultInfo, "Opened "+truncateOneLine(msg.target, 60))
		}
	}
	return nil
}

// mergePartial is the list and the homes after a listing of the open directory
// only: the fresh sessions plus the remembered ones of the other worktrees,
// last updated first. A session the model knows keeps its home.
func (m *Model) mergePartial(fresh []agent.Session, where map[string]git.Worktree) ([]agent.Session, map[string]git.Worktree) {
	all := append([]agent.Session(nil), fresh...)
	seen := map[string]bool{}
	for _, s := range fresh {
		seen[s.ID] = true
	}
	for _, s := range m.others {
		if !seen[s.ID] {
			all = append(all, s)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Updated.After(all[j].Updated) })
	out := map[string]git.Worktree{}
	for _, s := range all {
		if w, ok := m.where[s.ID]; ok {
			out[s.ID] = w
		} else if w, ok := where[s.ID]; ok {
			out[s.ID] = w
		}
	}
	return all, out
}

// sessionsEvery lists the sessions on every second status poll, about every
// 4s; every fifth listing is a full one.
func (m *Model) sessionsEvery() tea.Cmd {
	m.polls++
	if m.polls%2 == 0 {
		return m.sessionsCmd(m.partial >= 4)
	}
	return nil
}

func (m *Model) applyData(d dataMsg) tea.Cmd {
	if d.dir != "" && d.dir != m.repo.Dir {
		return nil
	}
	if d.err != nil {
		m.log.add("status: " + d.err.Error())
		return nil
	}
	if d.full && d.all != m.commits.all {
		return m.loadCmd(true) // read for the other view: read again
	}
	var cmd tea.Cmd
	changed := !reflect.DeepEqual(d.files, m.files.files) || d.head != m.head || d.state != m.state
	if !d.full && d.headHash != m.headHash {
		cmd = m.loadCmd(true) // HEAD moved elsewhere: refresh the rest
	}
	m.head, m.state, m.files.files = d.head, d.state, d.files
	if d.full {
		m.headHash = d.headHash
		m.branches.all, m.commits.commits, m.stashes.stashes = d.branches, d.commits, d.stashes
		m.commits.lanes, m.commits.inHead = buildLanes(d.commits), historyOf(d.commits, d.headHash)
		m.commits.listAll = d.all
		if w := m.commits.wantKey; w != "" {
			for _, c := range d.commits {
				if c.Hash == w {
					m.commits.list.key, m.commits.wantKey = w, ""
					break
				}
			}
		}
		m.tags, m.worktrees = d.tags, d.worktrees
		m.gen++
		if reload := m.reloadBranchDrill(); reload != nil {
			return tea.Batch(cmd, reload, m.relink())
		}
	} else if changed {
		m.gen++
	}
	if d.full || changed {
		return tea.Batch(cmd, m.relink())
	}
	return cmd
}

func (m *Model) netDone(msg netDoneMsg) tea.Cmd {
	m.net = nil
	switch {
	case msg.cancelled:
		m.log.add(msg.name + " cancelled")
		m.say(ui.ResultInfo, msg.name+" cancelled")
	case msg.err != nil:
		if msg.name == "push" && isRejected(msg.err) {
			m.confirm("Push rejected", "The remote has commits you do not have.\nForce push with lease?", func() tea.Cmd {
				return m.startNetRepo("push", func(ctx context.Context, r *git.Repo) error { return r.Push(ctx, true, false) })
			})
		} else {
			m.errorPopup(msg.err)
			m.say(ui.ResultError, msg.name+" failed: "+firstLine(msg.err.Error()))
		}
	}
	var link tea.Cmd
	if msg.err == nil && !msg.cancelled {
		m.say(ui.ResultOK, msg.name+" done")
		m.forgetUnresolved()
		link = m.relink()
	}
	return tea.Batch(m.loadCmd(true), link)
}

func isRejected(err error) bool {
	s := err.Error()
	return strings.Contains(s, "rejected") || strings.Contains(s, "non-fast-forward") || strings.Contains(s, "fetch first")
}

// ---- agent ----

// applySessions stores a session list and drops the pin of a session that is
// gone. The first list also decides where the program starts: --session opens
// the first session whose id starts with the given prefix; else, when a listed
// session is live and the focus is still on Status with no popup open, the
// focus goes to Agents with follow on. No later list moves the focus.
func (m *Model) applySessions(ss []agent.Session, where map[string]git.Worktree) tea.Cmd {
	cmd := m.storeSessions(ss, where)
	return tea.Batch(cmd, m.relink())
}

// refreshSessionFile reads the active session id from opts.SessionFile and
// reports whether it changed.
func (m *Model) refreshSessionFile() bool {
	if m.opts.SessionFile == "" {
		return false
	}
	b, err := os.ReadFile(m.opts.SessionFile)
	if err != nil {
		return false
	}
	id := strings.TrimSpace(string(b))
	if id == m.dockSession {
		return false
	}
	m.dockSession = id
	m.agents.drill = nil
	m.agents.follow = true
	m.agents.pin = id
	if id != "" {
		m.store.unfolded[id] = true
		m.agents.list.key = id
	} else {
		m.agents.list.key = ""
	}
	return true
}

// endedHide is how long after its last write an ended session stays listed.
const endedHide = 24 * time.Hour

// recentSessions drops the sessions that ended more than endedHide before now,
// except those whose id is in keep.
func recentSessions(ss []agent.Session, now time.Time, keep ...string) []agent.Session {
	var out []agent.Session
	for _, s := range ss {
		if !s.Live && now.Sub(s.Updated) > endedHide && !slices.Contains(keep, s.ID) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// storeSessions is applySessions without the marks.
func (m *Model) storeSessions(ss []agent.Session, where map[string]git.Worktree) tea.Cmd {
	m.refreshSessionFile()
	switched := m.switched // a new worktree knows no session yet: none of them is news
	m.switched = false
	keep := []string{m.dockSession, m.agents.pin}
	if prefix := m.opts.Session; prefix != "" && !m.started {
		for _, s := range ss {
			if strings.HasPrefix(s.ID, prefix) {
				keep = append(keep, s.ID)
				break
			}
		}
	}
	ss = recentSessions(ss, m.now(), keep...)
	var fresh *agent.Session // the newest live session not seen before
	for i := range ss {
		s := &ss[i]
		if s.Live && !m.store.seen[s.ID] && (fresh == nil || s.Started.After(fresh.Started) ||
			(s.Started.Equal(fresh.Started) && s.ID > fresh.ID)) {
			fresh = s
		}
	}
	if fresh != nil && m.started && !switched && m.activity != actAgents {
		m.agentsNew = true
	}
	m.store.top = m.dockSession
	m.store.setSessions(ss)
	if m.opts.SessionFile != "" && m.dockSession != "" {
		m.store.unfolded[m.dockSession] = true
		if m.agents.list.key == "" {
			m.agents.list.key = m.dockSession
		}
	}
	old := m.where
	m.where = where
	for _, s := range m.store.sessions { // the store keeps a missing session for one refresh
		if _, ok := m.where[s.ID]; !ok {
			if w, ok := old[s.ID]; ok {
				m.where[s.ID] = w
			}
		}
	}
	m.checkDrill()
	if _, ok := m.store.session(m.agents.pin); !ok && m.agents.pin != m.focusSID && m.agents.pin != m.dockSession {
		m.agents.pin = "" // a focused or dock session may be listed later
	}
	if id := m.reopen; id != "" {
		m.reopen = ""
		if s, ok := m.store.session(id); ok {
			return m.openAgents(s)
		}
	}
	if m.started {
		if fresh != nil && !m.agentPanes && !switched {
			return m.followSession(fresh.ID)
		}
		return m.syncAgents()
	}
	m.started = true
	if prefix := m.opts.Session; prefix != "" {
		m.opts.Session = ""
		for _, s := range ss {
			if strings.HasPrefix(s.ID, prefix) {
				return m.openAgents(s)
			}
		}
		m.say(ui.ResultError, "no session starts with "+prefix)
	}
	if !m.userMoved && m.focus == pFiles && m.activity == actSCM && m.popup == nil {
		for _, s := range ss {
			if s.Live {
				m.focus = pAgent
				m.activity = actAgents
				m.agents.follow = true
				break
			}
		}
	}
	return m.syncAgents()
}

// applyAgent stores a poll result of a session tracker: the notices about
// what changed, the follow selection and the spinner.
func (m *Model) applyAgent(msg agentMsg) tea.Cmd {
	before := ""
	if t := m.store.tracked[msg.id]; t != nil {
		before = t.err
	}
	prev, wasLoaded, ok := m.store.apply(msg)
	if !ok {
		return nil
	}
	cur := m.store.tracked[msg.id].snap
	if msg.err != nil && before == "" {
		m.say(ui.ResultError, "cannot read the session: "+oneLine(msg.err.Error()))
	}
	if wasLoaded {
		m.logAgentEvents(prev, cur)
		if snapRunning(prev) && !snapRunning(cur) {
			m.say(ui.ResultOK, m.sessionWord(cur.Session)+" finished"+sessionTag(cur.Session))
		}
	}
	m.checkDrill()
	m.followAgents()
	var cmd tea.Cmd
	if !wasLoaded || msg.changed {
		if m.scans == nil {
			m.scans = map[string]sessionLinks{}
		}
		t := m.store.tracked[msg.id]
		m.scans[msg.id] = scanLinks(t.snap, t.nodes, m.repo.Dir)
		cmd = m.relink()
	}
	if !m.spinning && m.store.running() {
		m.spinning = true
		return tea.Batch(cmd, tickSpin())
	}
	return cmd
}

// switchRepo re-opens the repository at dir (a worktree) and reloads everything.
func (m *Model) switchRepo(dir string) tea.Cmd {
	repo, err := git.Open(dir)
	if err != nil {
		m.errorPopup(err)
		return nil
	}
	if m.net != nil {
		m.net.cancel()
		m.net = nil
	}
	repo.LogFunc = m.log.add
	m.repo = repo
	m.headHash = ""
	m.files.files, m.files.list = nil, list{}
	m.branches = branchesPanel{}
	m.commits = commitsPanel{}
	m.stashes = stashPanel{}
	m.store = newAgentStore(m.src)
	m.switched = true
	m.focusPane, m.focusSID = "", ""
	m.where, m.listing = nil, false
	m.others, m.partial, m.reopen = nil, 0, ""
	m.links, m.scans, m.hashes, m.resolving = links{}, nil, nil, false
	m.proofs, m.proving = nil, false
	m.agents = agentsPanel{follow: true}
	m.main = mainView{}
	m.activity, m.sidebarOpen = actSCM, true
	m.focus, m.mainFocus = pFiles, false
	m.scm = newSCMPanel()
	m.explorer = newExplorerPanel()
	searchSeq := m.search.seq + 1
	m.search = newSearchPanel()
	m.search.seq = searchSeq
	compareSeq := m.compare.seq + 1
	m.compare = newComparePanel()
	m.compare.seq = compareSeq
	m.plugins = newPluginsPanel()
	m.filtering = false
	m.filterIn.SetValue("")
	m.log.add("switched to worktree " + repo.Dir)
	return m.startup()
}

// sessionTag names the session a notice comes from: " · title", cut to 30 cells.
func sessionTag(s agent.Session) string {
	t := truncateOneLine(oneLine(sanitizeText(s.Title)), 30)
	if t == "" {
		return ""
	}
	return " · " + t
}

func (m *Model) logAgentEvents(old, cur agent.Snapshot) {
	seen := map[string]agent.Subagent{}
	for _, s := range old.Subagents {
		seen[s.ID] = s
	}
	for _, s := range cur.Subagents {
		name := s.Type
		if name == "" {
			name = s.ID
		}
		name = oneLine(sanitizeText(name))
		prev, ok := seen[s.ID]
		switch {
		case !ok:
			m.log.add("subagent " + name + " started")
			m.say(ui.ResultInfo, "subagent "+name+" started"+sessionTag(cur.Session))
			if s.Finished {
				m.log.add("subagent " + name + " finished")
			}
		case !prev.Finished && s.Finished:
			m.log.add("subagent " + name + " finished")
			m.say(ui.ResultOK, "subagent "+name+" finished"+sessionTag(cur.Session))
		}
	}
}

// ---- lists ----

// sidebarPanel returns the panelID rendered in the Right Sidebar right now.
func (m *Model) sidebarPanel() panelID {
	switch m.activity {
	case actExplorer:
		return pExplorer
	case actSearch:
		return pSearch
	case actCompare:
		return pCompare
	case actAgents:
		return pAgent
	case actPlugins:
		return pPlugins
	default:
		if m.branches.drill != nil {
			return pBranches
		}
		if m.commits.sub != nil {
			return pCommits
		}
		return pSCM
	}
}

// switchActivity activates one of the 6 VS Code Activity Bar views.
func (m *Model) switchActivity(a activityView) tea.Cmd {
	if a < 0 || a >= numActivities {
		return nil
	}
	m.activity = a
	if a == actAgents {
		m.agentsNew = false
	}
	m.sidebarOpen = true
	m.mainFocus = false
	m.userMoved = true
	m.stopInlineFilter(false)
	m.blurSearch()
	switch a {
	case actAgents:
		m.focus = pAgent
		return m.syncAgents()
	case actSCM:
		if m.focus == pAgent || m.focus == pStatus {
			m.focus = pFiles
		}
	case actExplorer:
		return m.ensureExplorer()
	case actCompare:
		return m.ensureCompare()
	case actPlugins:
		return m.ensurePlugins()
	}
	return nil
}

// startInlineFilter activates live filtering inside the active right sidebar.
func (m *Model) startInlineFilter() {
	p := m.sidebarPanel()
	if p == pSearch {
		m.startSearch(true)
		return
	}
	l := m.listOf(p)
	m.filtering = true
	m.mainFocus = false
	m.filterIn.SetValue(l.filter)
	m.filterIn.CursorEnd()
	m.filterIn.Focus()
}

// stopInlineFilter exits inline filter mode, optionally clearing the filter text.
func (m *Model) stopInlineFilter(clear bool) {
	if clear {
		p := m.sidebarPanel()
		m.listOf(p).filter = ""
		m.filterIn.SetValue("")
	}
	m.filtering = false
	m.filterIn.Blur()
}

// effectiveFocus normalizes legacy pStatus focus to pFiles.
func (m *Model) effectiveFocus() panelID {
	if m.focus == pStatus {
		return pFiles
	}
	return m.focus
}

// syncLists re-finds every list selection after data or filters changed.
func (m *Model) syncLists() {
	for _, p := range []panelID{pAgent, pFiles, pBranches, pCommits, pStash, pExplorer, pSearch, pCompare, pPlugins} {
		l := m.listOf(p)
		items := m.items(p, 40)
		l.sync(items)
	}
	if m.activity == actSCM && m.branches.drill == nil && m.commits.sub == nil {
		// Ensure m.scm.meta is up to date before checking external updates.
		_ = m.items(pSCM, 40)
		f := m.effectiveFocus()
		meta, hasMeta := m.scm.meta[m.scm.list.key]
		sec := secChanges
		switch f {
		case pCommits:
			sec = secCommits
		case pBranches:
			sec = secBranches
		case pStash:
			sec = secStash
		case pFiles:
			keepChanges := hasMeta && meta.panel == pFiles && meta.childKey == m.files.list.key && meta.sec == secChanges
			if keepChanges {
				for _, x := range m.files.files {
					if x.Path == m.files.list.key && (x.Unstaged != ' ' || x.Untracked || x.Conflicted) {
						sec = secChanges
						goto fileSecDone
					}
				}
			}
			for _, x := range m.files.files {
				if x.Path == m.files.list.key && x.Staged != ' ' && !x.Untracked {
					sec = secStaged
					break
				}
			}
		fileSecDone:
		}
		if m.scm.lastChild == nil {
			m.scm.lastChild = map[panelID]string{}
		}
		curChild := m.listOf(f).key
		childChanged := curChild != "" && curChild != m.scm.lastChild[f]
		switch {
		case !hasMeta && curChild != "":
			m.scm.collapsed[sec] = false
			m.scm.list.key = scmKey(sec, curChild)
		case hasMeta && f != meta.panel:
			m.scm.collapsed[sec] = false
			if curChild != "" {
				m.scm.list.key = scmKey(sec, curChild)
			} else {
				m.scm.list.key = scmHeaderKey(sec)
			}
		case childChanged:
			m.scm.collapsed[sec] = false
			m.scm.list.key = scmKey(sec, curChild)
		}
		if curChild != "" {
			m.scm.lastChild[f] = curChild
		}
	}
	l := m.listOf(pSCM)
	l.sync(m.items(pSCM, 40))
}

func (m *Model) listOf(p panelID) *list {
	switch p {
	case pStatus:
		return &m.status
	case pFiles:
		return &m.files.list
	case pBranches:
		if d := m.branches.drill; d != nil {
			if d.sub != nil {
				return &d.sub.list
			}
			return &d.list
		}
		return &m.branches.list
	case pCommits:
		if m.commits.sub != nil {
			return &m.commits.sub.list
		}
		return &m.commits.list
	case pStash:
		return &m.stashes.list
	case pAgent:
		return m.agents.activeList()
	case pSCM:
		return &m.scm.list
	case pExplorer:
		return &m.explorer.list
	case pSearch:
		return &m.search.list
	case pCompare:
		return &m.compare.list
	case pPlugins:
		return &m.plugins.list
	}
	return &m.status
}

// items returns the (filtered) rows of a panel; w is the inner width.
func (m *Model) items(p panelID, w int) []item {
	var its []item
	switch p {
	case pFiles:
		its = m.filesItems(w)
	case pBranches:
		its = m.branchItems(w)
	case pCommits:
		its = m.commitItems(w)
	case pStash:
		its = m.stashItems(w)
	case pAgent:
		its = m.agentItems(w)
	case pSCM:
		its = m.scmItems(w)
	case pExplorer:
		its = m.explorerItems(w)
	case pSearch:
		its = m.searchItems(w)
	case pCompare:
		its = m.compareItems(w)
	case pPlugins:
		its = m.pluginsItems(w)
	}
	return filterItems(its, m.listOf(p).filter)
}

// ---- helpers ----

func (m *Model) errorPopup(err error) {
	m.popup = newError(err.Error())
	m.say(ui.ResultError, firstLine(err.Error()))
}

func (m *Model) confirm(title, body string, yes func() tea.Cmd) {
	m.popup = &popup{kind: pkConfirm, title: title, body: body, yes: yes}
}

// sessionWord names the runner of session s for a notice.
func (m *Model) sessionWord(s agent.Session) string {
	if r := s.Runner; r != "" {
		return r
	}
	return m.src.Name()
}

func repoName(r *git.Repo) string { return oneLine(sanitizeText(filepath.Base(r.Dir))) }

// defaultEditor picks the editor command: $EDITOR, then $VISUAL, then notepad
// on Windows, else the first of nano, vi and vim found on the PATH.
func defaultEditor() []string {
	for _, v := range []string{"EDITOR", "VISUAL"} {
		if ed := strings.Fields(os.Getenv(v)); len(ed) > 0 {
			return ed
		}
	}
	if runtime.GOOS == "windows" {
		return []string{"notepad"}
	}
	for _, name := range []string{"nano", "vi", "vim"} {
		if _, err := exec.LookPath(name); err == nil {
			return []string{name}
		}
	}
	return []string{"vi"}
}

// editorCmd opens path in the editor chosen by defaultEditor.
func (m *Model) editorCmd(path string) tea.Cmd {
	return m.editorCmdAtLine(path, 0)
}

// editorCmdAtLine opens path in defaultEditor, jumping to line when line > 0
// and the editor supports line-number flags.
func (m *Model) editorCmdAtLine(path string, line int) tea.Cmd {
	ed := defaultEditor()
	abs := filepath.Join(m.repo.Dir, filepath.FromSlash(path))
	args := append([]string(nil), ed[1:]...)
	if line > 0 {
		base := strings.ToLower(filepath.Base(ed[0]))
		switch base {
		case "vi", "vim", "nvim", "nano", "emacs", "hx", "helix":
			args = append(args, fmt.Sprintf("+%d", line), abs)
		case "code", "cursor":
			args = append(args, "--goto", fmt.Sprintf("%s:%d", abs, line))
		default:
			args = append(args, abs)
		}
	} else {
		args = append(args, abs)
	}
	c := exec.Command(ed[0], args...)
	c.Dir = m.repo.Dir
	return tea.ExecProcess(c, func(err error) tea.Msg { return editorDoneMsg{err} })
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
