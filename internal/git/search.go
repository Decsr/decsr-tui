package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// SearchHit is one matching line returned by Grep.
type SearchHit struct {
	Path string
	Line int
	Text string
}

// Grep searches tracked workspace files for a fixed string query and returns at
// most limit hits. An empty query or zero matches returns nil, nil.
func (r *Repo) Grep(query string, limit int) ([]SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 200
	}
	cmd := exec.Command("git", "-C", r.Dir, "-c", "core.quotepath=false",
		"grep", "-n", "-I", "--no-color", "-F", "-e", query)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		// Exit code 1 means zero matches (not an error).
		if errors.As(err, &ee) && ee.ExitCode() == 1 && stderr.Len() == 0 {
			return nil, nil
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("git grep: %s", msg)
	}
	var hits []SearchHit
	for _, raw := range strings.Split(stdout.String(), "\n") {
		if raw == "" {
			continue
		}
		first := strings.IndexByte(raw, ':')
		if first <= 0 {
			continue
		}
		rest := raw[first+1:]
		second := strings.IndexByte(rest, ':')
		if second <= 0 {
			continue
		}
		ln, err := strconv.Atoi(rest[:second])
		if err != nil {
			continue
		}
		hits = append(hits, SearchHit{
			Path: raw[:first],
			Line: ln,
			Text: strings.TrimRight(rest[second+1:], "\r"),
		})
		if len(hits) >= limit {
			break
		}
	}
	return hits, nil
}
