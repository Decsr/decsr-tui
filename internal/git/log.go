package git

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// LogGraph returns up to limit commits (limit <= 0: all) in topological order:
// no parent before all of its children. ref is where the walk starts (HEAD when
// empty); all adds every branch, remote branch and tag. Refs holds full ref
// names, as Decorations reads them.
func (r *Repo) LogGraph(ref string, all bool, limit int) ([]Commit, error) {
	var revs []string
	if ref != "" {
		revs = append(revs, ref)
	} else if r.hasCommits() {
		revs = append(revs, "HEAD")
	}
	if all {
		revs = append(revs, "--branches", "--remotes", "--tags")
	}
	if len(revs) == 0 {
		return nil, nil
	}
	args := []string{"log", "--topo-order", "--no-color", "--decorate=full", "--format=" + logFormat}
	if limit > 0 {
		args = append(args, "-n", strconv.Itoa(limit))
	}
	out, err := r.read(append(append(args, revs...), "--")...)
	if err != nil {
		return nil, err
	}
	return parseLog(out), nil
}

// RefKind tells what a Ref names.
type RefKind int

const (
	RefBranch RefKind = iota // a local branch
	RefRemote                // a remote branch
	RefTag
	RefHead // a detached HEAD
)

// Ref is one decoration of a commit.
type Ref struct {
	Name    string
	Kind    RefKind
	Current bool // the checked-out branch, or the detached HEAD
}

// Decorations parses the Refs of a commit that LogGraph returned.
func Decorations(refs string) []Ref {
	var current, branches, tags, remotes []Ref
	for _, e := range strings.Split(refs, ", ") {
		switch {
		case e == "HEAD":
			current = append(current, Ref{"HEAD", RefHead, true})
		case strings.HasPrefix(e, "HEAD -> refs/heads/"):
			current = append(current, Ref{strings.TrimPrefix(e, "HEAD -> refs/heads/"), RefBranch, true})
		case strings.HasPrefix(e, "tag: refs/tags/"):
			tags = append(tags, Ref{Name: strings.TrimPrefix(e, "tag: refs/tags/"), Kind: RefTag})
		case strings.HasPrefix(e, "refs/heads/"):
			branches = append(branches, Ref{Name: strings.TrimPrefix(e, "refs/heads/"), Kind: RefBranch})
		case strings.HasPrefix(e, "refs/remotes/"):
			n := strings.TrimPrefix(e, "refs/remotes/")
			if !strings.HasSuffix(n, "/HEAD") {
				remotes = append(remotes, Ref{Name: n, Kind: RefRemote})
			}
		}
	}
	return append(append(append(current, branches...), tags...), remotes...)
}

var hashRe = regexp.MustCompile(`^[0-9a-f]{4,40}$`)

// ResolveCommits maps each abbreviated hash to the full hash of the one commit
// it names. A hash that names no commit, or more than one object, is left out.
func (r *Repo) ResolveCommits(short []string) (map[string]string, error) {
	res := map[string]string{}
	var asked []string
	var in strings.Builder
	for _, h := range short {
		if hashRe.MatchString(h) {
			asked = append(asked, h)
			in.WriteString(h + "^{commit}\n")
		}
	}
	if len(asked) == 0 {
		return res, nil
	}
	out, err := r.execEnv(context.Background(), in.String(), false, nil, "cat-file", "--batch-check")
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		f := strings.Fields(line)
		if i < len(asked) && len(f) >= 2 && f[1] == "commit" && strings.HasPrefix(f[0], strings.ToLower(asked[i])) {
			res[asked[i]] = f[0]
		}
	}
	return res, nil
}

// FileAt returns the text of path (relative to the repository, slash
// separated) in the commit rev, converted as the working tree would hold it
// (content filters, line endings). exists is false when the commit has no
// such file. An error means the file is there but could not be read or is
// larger than limit bytes.
func (r *Repo) FileAt(rev, path string, limit int64) (text string, exists bool, err error) {
	if rev == "" {
		return "", false, nil
	}
	spec := rev + ":" + path
	if _, err := r.read("cat-file", "-e", spec); err != nil {
		return "", false, nil
	}
	sz, err := r.read("cat-file", "-s", spec)
	if err != nil {
		return "", true, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(sz), 10, 64)
	if err != nil {
		return "", true, err
	}
	if n > limit {
		return "", true, fmt.Errorf("%s is larger than %d bytes", spec, limit)
	}
	out, err := r.read("cat-file", "--filters", spec)
	if err != nil {
		return "", true, err
	}
	return out, true, nil
}
