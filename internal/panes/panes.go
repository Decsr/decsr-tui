// Package panes lists the panes of a tmux window, read-only.
package panes

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Pane is one tmux pane.
type Pane struct {
	ID, Command, Path string
	Active            bool
	ServerStart       time.Time // when the tmux server started; zero when unknown
}

// Lister lists the panes of the tmux window that holds pane self.
type Lister interface {
	Panes(self string) ([]Pane, error)
}

type tmux struct{}

// Tmux returns a Lister backed by the tmux command line.
func Tmux() Lister { return tmux{} }

func (tmux) Panes(self string) ([]Pane, error) {
	if self == "" {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "tmux", "list-panes", "-t", self, "-F",
		"#{pane_id}\t#{pane_active}\t#{pane_current_command}\t#{pane_current_path}\t#{start_time}").Output()
	if err != nil {
		return nil, fmt.Errorf("tmux list-panes: %w", err)
	}
	return parse(string(out)), nil
}

func parse(out string) []Pane {
	var res []Pane
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r\n")
		f := strings.Split(line, "\t")
		if len(f) != 5 || !strings.HasPrefix(f[0], "%") {
			continue
		}
		p := Pane{ID: f[0], Active: f[1] == "1", Command: f[2], Path: f[3]}
		if sec, err := strconv.ParseInt(f[4], 10, 64); err == nil {
			p.ServerStart = time.Unix(sec, 0)
		}
		res = append(res, p)
	}
	return res
}
