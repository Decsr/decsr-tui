package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Decsr/decsr-tui/internal/git"
)

func TestFuzzyCompareRefPickerAndCustomInput(t *testing.T) {
	m := newTestModel(t, nil)
	gitIn(t, m.repo.Dir, "checkout", "-b", "topic")
	commitFile(t, m, "x.txt", "x\n", "topic change")
	press(m, "R", "4")

	press(m, "b")
	if m.popup == nil || m.popup.kind != pkPalette || m.popup.title != "Compare: Pick Base Ref" {
		t.Fatalf("expected fuzzy Compare Base palette, got %+v", m.popup)
	}
	typeText(m, "main")
	if len(m.popup.filtered) == 0 || m.popup.filtered[0].label != "main" {
		t.Fatalf("expected main in filtered Compare refs, got %+v", m.popup.filtered)
	}
	press(m, "enter")
	if m.compare.base != "main" {
		t.Fatalf("expected compare base main, got %q", m.compare.base)
	}

	press(m, "t")
	typeText(m, "Enter custom ref")
	press(m, "enter")
	if m.popup == nil || m.popup.kind != pkInput {
		t.Fatalf("expected custom ref input popup, got %+v", m.popup)
	}
	press(m, "ctrl+u")
	m.popup.in.SetValue("HEAD~1")
	press(m, "enter")
	if m.compare.target != "HEAD~1" {
		t.Fatalf("expected compare target HEAD~1, got %q", m.compare.target)
	}
}

func TestConflictMenuAndResolution(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "c.txt", "base\n")
	gitIn(t, m.repo.Dir, "add", "c.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "base")
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", "side")
	writeFile(t, m.repo.Dir, "c.txt", "theirs\n")
	gitIn(t, m.repo.Dir, "commit", "-aq", "-m", "theirs")
	gitIn(t, m.repo.Dir, "checkout", "-q", "main")
	writeFile(t, m.repo.Dir, "c.txt", "ours\n")
	gitIn(t, m.repo.Dir, "commit", "-aq", "-m", "ours")
	_ = m.repo.Merge("side")
	press(m, "R")
	m.selectSCMChild(pFiles, "c.txt")

	press(m, "r")
	if m.popup == nil || m.popup.kind != pkMenu || !strings.Contains(m.popup.title, "Resolve c.txt") {
		t.Fatalf("expected conflict menu, got %+v", m.popup)
	}
	press(m, "t")
	for _, f := range m.files.files {
		if f.Path == "c.txt" && f.Conflicted {
			t.Fatal("c.txt should be resolved and no longer conflicted")
		}
	}
}

func TestSearchCaseAndRegexToggles(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "note.txt", "CamelCaseToken\nnum_42_end\n")
	gitIn(t, m.repo.Dir, "add", "note.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add note")

	press(m, "2", "/")
	typeText(m, "camelcasetoken")
	press(m, "enter")
	if len(m.search.hits) != 0 {
		t.Fatalf("expected 0 case-sensitive hits, got %d", len(m.search.hits))
	}
	press(m, "c")
	if !m.search.ignoreCase || len(m.search.hits) != 1 {
		t.Fatalf("expected 1 hit after case-insensitive toggle, ignoreCase=%v hits=%d", m.search.ignoreCase, len(m.search.hits))
	}

	press(m, "/")
	m.search.input.SetValue("num_[0-9]+_end")
	press(m, "enter")
	if len(m.search.hits) != 0 {
		t.Fatalf("expected 0 literal hits for regex pattern, got %d", len(m.search.hits))
	}
	press(m, "r")
	if !m.search.regex || len(m.search.hits) != 1 {
		t.Fatalf("expected 1 hit after regex toggle, regex=%v hits=%d", m.search.regex, len(m.search.hits))
	}
}

func TestCopySelectedWithMockClipboard(t *testing.T) {
	var copied string
	orig := writeClipboard
	writeClipboard = func(s string) error {
		copied = s
		return nil
	}
	t.Cleanup(func() { writeClipboard = orig })

	m := newTestModel(t, nil)
	press(m, pk(pCommits), "y")
	if copied == "" || copied != m.headHash {
		t.Fatalf("expected head SHA %q copied, got %q", m.headHash, copied)
	}
}

func TestCommitLogPaginationLoadMore(t *testing.T) {
	m := newTestModel(t, nil)
	commits := make([]git.Commit, commitLimit)
	for i := range commits {
		commits[i] = git.Commit{Hash: fmt.Sprintf("%040x", i+1), Short: fmt.Sprintf("%07x", i+1), Subject: fmt.Sprintf("c%d", i)}
	}
	m.commits.commits = commits
	its := m.commitItems(40)
	if len(its) != commitLimit+1 || its[len(its)-1].key != "__load_more__" {
		t.Fatalf("expected __load_more__ sentinel at end, got len=%d last=%+v", len(its), its[len(its)-1])
	}
	m.commits.list.key = "__load_more__"
	press(m, pk(pCommits), "enter")
	if m.commitReadLimit() != 2*commitLimit {
		t.Fatalf("expected commit limit doubled to %d, got %d", 2*commitLimit, m.commitReadLimit())
	}
}
