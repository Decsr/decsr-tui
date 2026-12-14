// decsr-tui is a git TUI that also watches coding-agent sessions.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/agent/agy"
	"github.com/Decsr/decsr-tui/internal/agent/claude"
	"github.com/Decsr/decsr-tui/internal/agent/codex"
	"github.com/Decsr/decsr-tui/internal/agent/opencode"
	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/panes"
	"github.com/Decsr/decsr-tui/internal/tui"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// version is set at release time with -ldflags "-X main.version=...".
var version = ""

func resolveVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

// sources builds the agent source from the runners the config enables.
func sources(names []string) agent.Source {
	ctor := map[string]func() agent.Source{"claude": claude.New, "codex": codex.New, "opencode": opencode.New, "agy": agy.New}
	var ss []agent.Source
	for _, n := range names {
		if f, ok := ctor[n]; ok {
			ss = append(ss, f())
		}
	}
	if len(ss) == 1 {
		return ss[0]
	}
	return agent.Multi(ss...)
}

func main() {
	session := flag.String("session", "", "open the agent session whose id starts with this")
	sessionFile := flag.String("session-file", "", "file containing the single active session id to track")
	dock := flag.Bool("dock", false, "compact right-rail Flight Deck layout starting on Agents with follow on")
	cfgPath := flag.String("config", "", "config file (default: $"+config.Env+" or the user config dir)")
	theme := flag.String("theme", "", "colour theme: auto, galaxy, dark or light (default: the config's theme, else auto)")
	icons := flag.String("icons", "", "icon set: unicode, nerd or ascii (default: the config's icons, else unicode)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: decsr-tui [--dock] [--session <id-prefix>] [--session-file <file>] [--config <file>] [--theme auto|galaxy|dark|light] [--icons unicode|nerd|ascii] [--version] [repo-dir]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("decsr-tui", resolveVersion())
		return
	}
	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	path := *cfgPath
	if path == "" {
		path = config.DefaultPath()
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "decsr-tui: config:", err)
		os.Exit(1)
	}
	mode := cfg.Theme
	if *theme != "" {
		mode = *theme
	}
	if !ui.ValidTheme(mode) {
		fmt.Fprintf(os.Stderr, "decsr-tui: theme %q is not auto, galaxy, dark or light\n", mode)
		os.Exit(1)
	}
	if *icons != "" {
		cfg.Icons = *icons
	}
	if !config.ValidIcons(cfg.Icons) {
		fmt.Fprintf(os.Stderr, "decsr-tui: icons %q is not unicode, nerd or ascii\n", cfg.Icons)
		os.Exit(1)
	}
	ui.Apply(mode, nil) // before the program starts: the terminal query must not race the input loop
	src := sources(cfg.Agents)
	if c, ok := src.(io.Closer); ok {
		defer c.Close() // os.Exit below skips it: the OS then closes the handles
	}
	opts := tui.Options{Session: *session, SessionFile: *sessionFile, Dock: *dock, Config: cfg}
	if runtime.GOOS != "windows" && os.Getenv("TMUX") != "" && os.Getenv("TMUX_PANE") != "" {
		opts.Pane, opts.Panes = os.Getenv("TMUX_PANE"), panes.Tmux()
	}
	m, err := tui.New(dir, src, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "decsr-tui:", err)
		os.Exit(1)
	}
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "decsr-tui:", err)
		os.Exit(1)
	}
}
