package git

import (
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
