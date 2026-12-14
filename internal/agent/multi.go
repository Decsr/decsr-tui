package agent

import (
	"io"
	"sort"
	"strings"
)

type multi struct{ sources []Source }

// Multi merges several sources into one named "all". A source that fails is skipped.
func Multi(sources ...Source) Source { return &multi{sources: sources} }

func (m *multi) Name() string { return "all" }

// Close closes the sources that hold files open.
func (m *multi) Close() error {
	var first error
	for _, s := range m.sources {
		if c, ok := s.(io.Closer); ok {
			if err := c.Close(); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

func (m *multi) Sessions(repoDir string) ([]Session, error) {
	var out []Session
	for _, s := range m.sources {
		ss, err := s.Sessions(repoDir)
		if err != nil {
			continue
		}
		out = append(out, ss...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

// Stamp joins Name:Stamp of each source that implements Stamper.
func (m *multi) Stamp(repoDir string) string {
	var parts []string
	for _, s := range m.sources {
		if st, ok := s.(Stamper); ok {
			parts = append(parts, s.Name()+":"+st.Stamp(repoDir))
		}
	}
	return strings.Join(parts, "\n")
}

// Open routes the session to the source named by Session.Runner.
func (m *multi) Open(s Session) Tracker {
	for _, src := range m.sources {
		if src.Name() == s.Runner {
			return src.Open(s)
		}
	}
	return emptyTracker{s}
}

type emptyTracker struct{ s Session }

func (emptyTracker) Poll() (bool, error)  { return false, nil }
func (e emptyTracker) Snapshot() Snapshot { return Snapshot{Session: e.s} }
