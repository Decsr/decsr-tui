package tui

import (
	"strings"
	"testing"
)

func TestEnterOnStashShowsItInMainPane(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "a.txt", "changed\n")
	press(m, "R", pk(pFiles), "s")
	typeText(m, "wip")
	press(m, "enter")
	press(m, pk(pStash))
	resize(m, 45, 17)
	if strings.Contains(plain(m), "- line1") {
		t.Fatalf("diff visible before enter:\n%s", plain(m))
	}
	press(m, "enter")
	if !m.mainFocus {
		t.Fatal("enter did not give the focus to the main pane")
	}
	if !strings.Contains(plain(m), "- line1") {
		t.Fatalf("diff not in the view:\n%s", plain(m))
	}
	press(m, "esc")
	if m.mainFocus || m.focus != pStash {
		t.Fatalf("esc: mainFocus=%v focus=%v", m.mainFocus, m.focus)
	}
	if got := bindingKeys(m); !strings.HasSuffix(got, " enter") {
		t.Fatalf("keys %q", got)
	}
}

func TestEnterOnWorktreeShowsItInMainPane(t *testing.T) {
	m := newTestModel(t, nil)
	press(m, pk(pBranches), "]", "]", "]")
	resize(m, 45, 17)
	if strings.Contains(plain(m), "branch  main") {
		t.Fatalf("facts visible before enter:\n%s", plain(m))
	}
	press(m, "enter")
	if !m.mainFocus {
		t.Fatal("enter did not give the focus to the main pane")
	}
	if !strings.Contains(plain(m), "branch  main") {
		t.Fatalf("facts not in the view:\n%s", plain(m))
	}
	press(m, "esc")
	if m.mainFocus || m.focus != pBranches {
		t.Fatalf("esc: mainFocus=%v focus=%v", m.mainFocus, m.focus)
	}
	if got := bindingKeys(m); !strings.HasSuffix(got, " enter") {
		t.Fatalf("keys %q", got)
	}
}
