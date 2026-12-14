package git

import (
	"bufio"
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

// GrepOpts configures git grep matching behavior.
type GrepOpts struct {
	IgnoreCase bool
	Regex      bool
}

// Grep searches tracked workspace files for a fixed string query and returns at
// most limit hits. An empty query or zero matches returns nil, nil.
func (r *Repo) Grep(query string, limit int) ([]SearchHit, error) {
	return r.GrepWithOpts(query, limit, GrepOpts{})
}

// parseGrepLine reads one "path\0line\0text" record of git grep -n -z.
func parseGrepLine(raw []byte) (SearchHit, bool) {
	p1 := bytes.IndexByte(raw, 0)
	if p1 <= 0 {
		return SearchHit{}, false
	}
	rest := raw[p1+1:]
	p2 := bytes.IndexByte(rest, 0)
	if p2 <= 0 {
		return SearchHit{}, false
	}
	ln, err := strconv.Atoi(string(rest[:p2]))
	if err != nil {
		return SearchHit{}, false
	}
	return SearchHit{
		Path: string(raw[:p1]),
		Line: ln,
		Text: strings.TrimRight(string(rest[p2+1:]), "\r"),
	}, true
}

// GrepWithOpts searches tracked workspace files with case/regex options.
func (r *Repo) GrepWithOpts(query string, limit int, opts GrepOpts) ([]SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 200
	}
	args := []string{"-C", r.Dir, "-c", "core.quotepath=false",
		"grep", "-n", "-I", "-z", "--no-color"}
	if opts.IgnoreCase {
		args = append(args, "-i")
	}
	if opts.Regex {
		args = append(args, "-E")
	} else {
		args = append(args, "-F")
	}
	args = append(args, "-e", query)
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("git grep: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("git grep: %w", err)
	}

	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var hits []SearchHit
	stoppedEarly := false
	for sc.Scan() {
		hit, ok := parseGrepLine(sc.Bytes())
		if !ok {
			continue
		}
		hits = append(hits, hit)
		if len(hits) >= limit {
			stoppedEarly = true
			break
		}
	}
	scanErr := sc.Err()
	if stoppedEarly && cmd.Process != nil {
		_ = stdout.Close()
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	if stoppedEarly {
		return hits, nil
	}
	if scanErr != nil {
		return hits, fmt.Errorf("git grep: %w", scanErr)
	}
	if waitErr != nil {
		var ee *exec.ExitError
		// Exit code 1 means zero matches (not an error).
		if errors.As(waitErr, &ee) && ee.ExitCode() == 1 && stderr.Len() == 0 {
			return nil, nil
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return nil, fmt.Errorf("git grep: %s", msg)
	}
	return hits, nil
}
