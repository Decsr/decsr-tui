package tui

import "testing"

func TestBranchPickerCheckoutOther(t *testing.T) {
	m := newTestModel(t, nil)
	gitIn(t, m.repo.Dir, "checkout", "-b", "feature")
	press(m, "R")

	press(m, "B")
	if m.popup == nil || m.popup.kind != pkPalette || m.popup.title != "Checkout Branch" {
		t.Fatalf("unexpected popup: %+v", m.popup)
	}
	if len(m.popup.filtered) < 2 {
		t.Fatalf("expected at least 2 entries, got %d", len(m.popup.filtered))
	}
	if got := m.popup.filtered[m.popup.cur].label; got != "main" {
		t.Fatalf("expected cursor on other branch %q, got %q (cur=%d)", "main", got, m.popup.cur)
	}

	press(m, "enter")
	if m.popup != nil {
		t.Fatalf("expected popup closed, got %+v", m.popup)
	}
	if m.head.Branch != "main" {
		t.Fatalf("expected branch %q, got %q", "main", m.head.Branch)
	}
}

func TestBranchPickerFilterAndCheckout(t *testing.T) {
	m := newTestModel(t, nil)
	gitIn(t, m.repo.Dir, "branch", "alpha")
	gitIn(t, m.repo.Dir, "branch", "beta")
	press(m, "R")

	press(m, "B")
	typeText(m, "beta")
	if len(m.popup.filtered) == 0 || m.popup.filtered[m.popup.cur].label != "beta" {
		t.Fatalf("expected filtered entry %q, got %+v", "beta", m.popup.filtered)
	}
	press(m, "enter")
	if m.head.Branch != "beta" {
		t.Fatalf("expected branch %q, got %q", "beta", m.head.Branch)
	}
}

func TestBranchPickerFromMainFocusAndPalette(t *testing.T) {
	m := newTestModel(t, nil)
	m.mainFocus = true

	press(m, "B")
	if m.popup == nil || m.popup.kind != pkPalette || m.popup.title != "Checkout Branch" {
		t.Fatalf("expected Checkout Branch popup from mainFocus, got %+v", m.popup)
	}
	press(m, "esc")

	m.mainFocus = false
	press(m, "ctrl+p")
	if m.popup == nil || m.popup.kind != pkPalette {
		t.Fatalf("expected Command Palette popup, got %+v", m.popup)
	}
	typeText(m, "Checkout / switch branch")
	if len(m.popup.filtered) == 0 || m.popup.filtered[0].label != "Checkout / switch branch" {
		t.Fatalf("expected Checkout / switch branch in palette, got %+v", m.popup.filtered)
	}
	press(m, "enter")
	if m.popup == nil || m.popup.kind != pkPalette || m.popup.title != "Checkout Branch" {
		t.Fatalf("expected Checkout Branch popup from palette, got %+v", m.popup)
	}
}

func TestBranchPickerCreateNew(t *testing.T) {
	m := newTestModel(t, nil)
	press(m, "B")
	typeText(m, "Create new")
	if len(m.popup.filtered) == 0 || m.popup.filtered[m.popup.cur].category != "New" {
		t.Fatalf("expected New entry, got %+v", m.popup.filtered)
	}
	press(m, "enter")
	if m.popup == nil || m.popup.kind != pkInput {
		t.Fatalf("expected input popup, got %+v", m.popup)
	}
	typeText(m, "new-br")
	press(m, "enter")
	if m.head.Branch != "new-br" {
		t.Fatalf("expected branch %q, got %q", "new-br", m.head.Branch)
	}
}
