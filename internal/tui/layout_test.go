package tui

import (
	"reflect"
	"testing"
)

var layoutKinds = []panelKind{kindRegular, kindRegular, kindRegular, kindSmall, kindRegular}

// sixKinds is a six-panel column with a fixed panel first and a small one last.
var sixKinds = []panelKind{kindFixed, kindRegular, kindRegular, kindRegular, kindRegular, kindSmall}

// P builds a panelRect.
func P(id panelID, x, y, w, h int) panelRect { return panelRect{id, rect{x, y, w, h}} }

// TestArrangement checks the arrangement chosen for each terminal size.
func TestArrangement(t *testing.T) {
	cases := []struct {
		w, h int
		want arrangement
	}{
		{29, 7, arrTooSmall}, {30, 7, arrTooSmall}, {29, 8, arrTooSmall}, {0, 0, arrTooSmall}, {-1, -1, arrTooSmall},
		{30, 8, arrSingle}, {59, 19, arrSingle},
		{60, 19, arrSide}, {79, 19, arrSide}, {80, 8, arrSide}, {80, 20, arrSide}, {200, 50, arrSide},
		{30, 20, arrStacked}, {79, 20, arrStacked},
	}
	for _, c := range cases {
		out := computeLayout(layoutIn{w: c.w, h: c.h, kinds: layoutKinds})
		if out.arr != c.want {
			t.Errorf("%dx%d: arr = %v, want %v", c.w, c.h, out.arr, c.want)
		}
		if c.want == arrTooSmall && !reflect.DeepEqual(out, layoutOut{}) {
			t.Errorf("%dx%d: too small but got %+v", c.w, c.h, out)
		}
	}
}

// TestLayoutRects compares the whole layoutOut for fixed cases.
func TestLayoutRects(t *testing.T) {
	// The fixture is five panels of the engine, not the model's panels.
	const (
		F, B, C, S, A = panelID(0), panelID(1), panelID(2), panelID(3), panelID(4)
	)
	cases := []struct {
		name string
		in   layoutIn
		want layoutOut
	}{
		{"A", layoutIn{w: 80, h: 24, focus: F, wantLog: true}, layoutOut{arr: arrSide, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 30, 16), P(B, 0, 16, 30, 1), P(C, 0, 17, 30, 1), P(S, 0, 18, 30, 1), P(A, 0, 19, 30, 1)},
			main:   rect{30, 0, 50, 20}}},
		{"B", layoutIn{w: 80, h: 24, focus: C}, layoutOut{arr: arrSide, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 30, 1), P(B, 0, 1, 30, 1), P(C, 0, 2, 30, 16), P(S, 0, 18, 30, 1), P(A, 0, 19, 30, 1)},
			main:   rect{30, 0, 50, 20}}},
		{"C", layoutIn{w: 120, h: 40, focus: F, wantLog: true}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(F, 0, 0, 42, 18), P(B, 0, 18, 42, 5), P(C, 0, 23, 42, 5), P(S, 0, 28, 42, 3), P(A, 0, 31, 42, 5)},
			main:   rect{42, 0, 78, 36}}},
		{"D", layoutIn{w: 200, h: 50, focus: F, wantLog: true}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(F, 0, 0, 56, 23), P(B, 0, 23, 56, 5), P(C, 0, 28, 56, 5), P(S, 0, 33, 56, 3), P(A, 0, 36, 56, 5)},
			log:    rect{0, 41, 56, 5}, main: rect{56, 0, 144, 46}}},
		{"E", layoutIn{w: 200, h: 50, focus: F}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(F, 0, 0, 56, 25), P(B, 0, 25, 56, 6), P(C, 0, 31, 56, 6), P(S, 0, 37, 56, 3), P(A, 0, 40, 56, 6)},
			main:   rect{56, 0, 144, 46}}},
		{"F", layoutIn{w: 200, h: 50, focus: S}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(F, 0, 0, 56, 5), P(B, 0, 5, 56, 5), P(C, 0, 10, 56, 5), P(S, 0, 15, 56, 26), P(A, 0, 41, 56, 5)},
			main:   rect{56, 0, 144, 46}}},
		{"G", layoutIn{w: 70, h: 45, focus: F}, layoutOut{arr: arrStacked, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 70, 12), P(B, 0, 12, 70, 1), P(C, 0, 13, 70, 1), P(S, 0, 14, 70, 1), P(A, 0, 15, 70, 1)},
			main:   rect{0, 16, 70, 25}}},
		{"H", layoutIn{w: 60, h: 20, focus: F}, layoutOut{arr: arrStacked, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 60, 6), P(B, 0, 6, 60, 1), P(C, 0, 7, 60, 1), P(S, 0, 8, 60, 1), P(A, 0, 9, 60, 1)},
			main:   rect{0, 10, 60, 6}}},
		{"I", layoutIn{w: 45, h: 18, focus: F}, layoutOut{arr: arrSingle, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 45, 10), P(B, 0, 10, 45, 1), P(C, 0, 11, 45, 1), P(S, 0, 12, 45, 1), P(A, 0, 13, 45, 1)}}},
		{"J", layoutIn{w: 45, h: 18, mainFocus: true}, layoutOut{arr: arrSingle,
			strip: rect{0, 0, 45, 1}, main: rect{0, 1, 45, 13}}},
		{"K", layoutIn{w: 30, h: 10, focus: F}, layoutOut{arr: arrSingle, side: sideStrip,
			panels: []panelRect{P(F, 0, 1, 30, 5)}, strip: rect{0, 0, 30, 1}}},
		{"L", layoutIn{w: 120, h: 40, mode: modeHalf, focus: F}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(F, 0, 0, 60, 18), P(B, 0, 18, 60, 5), P(C, 0, 23, 60, 5), P(S, 0, 28, 60, 3), P(A, 0, 31, 60, 5)},
			main:   rect{60, 0, 60, 36}}},
		{"M half", layoutIn{w: 120, h: 40, mode: modeHalf, mainFocus: true}, layoutOut{arr: arrSide,
			strip: rect{0, 0, 120, 1}, main: rect{0, 1, 120, 35}}},
		{"M full", layoutIn{w: 120, h: 40, mode: modeFull, mainFocus: true}, layoutOut{arr: arrSide,
			strip: rect{0, 0, 120, 1}, main: rect{0, 1, 120, 35}}},
		{"N", layoutIn{w: 120, h: 40, mode: modeFull, focus: F, wantLog: true}, layoutOut{arr: arrSide, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 120, 32), P(B, 0, 32, 120, 1), P(C, 0, 33, 120, 1), P(S, 0, 34, 120, 1), P(A, 0, 35, 120, 1)}}},
		{"O", layoutIn{w: 100, h: 10, focus: F}, layoutOut{arr: arrSide, side: sideStrip,
			panels: []panelRect{P(F, 0, 1, 35, 5)}, strip: rect{0, 0, 35, 1}, main: rect{35, 0, 65, 6}}},
		{"P", layoutIn{w: 70, h: 45, mode: modeHalf, focus: F}, layoutOut{arr: arrStacked, side: sideCollapsed,
			panels: []panelRect{P(F, 0, 0, 70, 16), P(B, 0, 16, 70, 1), P(C, 0, 17, 70, 1), P(S, 0, 18, 70, 1), P(A, 0, 19, 70, 1)},
			main:   rect{0, 20, 70, 21}}},
	}
	for _, c := range cases {
		c.in.kinds = layoutKinds
		got := computeLayout(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

// TestLayoutInvariants checks geometry rules over a sweep of sizes and inputs.
func TestLayoutInvariants(t *testing.T) {
	for _, kinds := range [][]panelKind{layoutKinds, sixKinds} {
		for w := 30; w <= 220; w += 7 {
			for h := 8; h <= 70; h++ {
				for focus := panelID(0); focus < panelID(len(kinds)); focus++ {
					for mode := modeNormal; mode <= modeFull; mode++ {
						for _, mf := range []bool{false, true} {
							for _, lg := range []bool{false, true} {
								in := layoutIn{w: w, h: h, kinds: kinds, focus: focus, mainFocus: mf, mode: mode, wantLog: lg}
								checkLayout(t, in, computeLayout(in))
							}
						}
					}
				}
			}
		}
	}
}

// checkLayout asserts the invariants of one layout result.
func checkLayout(t *testing.T, in layoutIn, out layoutOut) {
	t.Helper()
	bh := in.h - chromeRows
	var rects []rect
	for _, p := range out.panels {
		rects = append(rects, p.rect)
	}
	for _, r := range []rect{out.strip, out.log, out.main} {
		if r.w > 0 && r.h > 0 {
			rects = append(rects, r)
		}
	}
	area := 0
	for i, r := range rects {
		if r.x < 0 || r.y < 0 || r.x+r.w > in.w || r.y+r.h > bh {
			t.Fatalf("%+v: rect %+v outside %dx%d", in, r, in.w, bh)
		}
		area += r.w * r.h
		for _, o := range rects[i+1:] {
			if r.x < o.x+o.w && o.x < r.x+r.w && r.y < o.y+o.h && o.y < r.y+r.h {
				t.Fatalf("%+v: %+v overlaps %+v", in, r, o)
			}
		}
	}
	if area != in.w*bh {
		t.Fatalf("%+v: area %d, want %d", in, area, in.w*bh)
	}
	grow := int(in.focus)
	if in.kinds[grow] == kindFixed {
		for i, k := range in.kinds {
			if k == kindRegular {
				grow = i
				break
			}
		}
	}
	focusH := 0
	for _, p := range out.panels {
		if p.h != 1 && (p.h < 3 || p.w < 12) {
			t.Fatalf("%+v: bad panel %+v", in, p)
		}
		if int(p.id) == grow {
			focusH = p.h
		}
		if in.kinds[p.id] == kindFixed && p.h != 1 && out.side != sideStrip && p.h != smallH {
			t.Fatalf("%+v: fixed panel %+v is not %d rows", in, p, smallH)
		}
	}
	if out.main.w > 0 && (out.main.h < 3 || out.main.w < 12) {
		t.Fatalf("%+v: bad main %+v", in, out.main)
	}
	mainAlone := len(out.panels) == 0 && out.strip.h == 1
	switch {
	case mainAlone:
	case out.side == sideStrip:
		if len(out.panels) != 1 || out.panels[0].id != in.focus {
			t.Fatalf("%+v: strip panels %+v", in, out.panels)
		}
	default:
		seen := map[panelID]int{}
		for _, p := range out.panels {
			seen[p.id]++
		}
		for id := panelID(0); id < panelID(len(in.kinds)); id++ {
			if seen[id] != 1 {
				t.Fatalf("%+v: panel %d appears %d times", in, id, seen[id])
			}
		}
	}
	if out.side == sideShared {
		for _, p := range out.panels {
			if p.h > focusH {
				t.Fatalf("%+v: panel %+v taller than the grow panel (%d)", in, p, focusH)
			}
		}
	}
}

// TestLayoutRectsSixPanels checks a column with a fixed panel first.
func TestLayoutRectsSixPanels(t *testing.T) {
	const St, Ag, Fi, Br, Co, Sh panelID = 0, 1, 2, 3, 4, 5
	sharedA := []panelRect{P(St, 0, 0, 42, 3), P(Ag, 0, 3, 42, 15), P(Fi, 0, 18, 42, 5), P(Br, 0, 23, 42, 5), P(Co, 0, 28, 42, 5), P(Sh, 0, 33, 42, 3)}
	cases := []struct {
		name string
		in   layoutIn
		want layoutOut
	}{
		{"a", layoutIn{w: 120, h: 40, focus: Ag, wantLog: true}, layoutOut{arr: arrSide, side: sideShared,
			panels: sharedA, main: rect{42, 0, 78, 36}}},
		{"b", layoutIn{w: 120, h: 40, focus: St}, layoutOut{arr: arrSide, side: sideShared,
			panels: sharedA, main: rect{42, 0, 78, 36}}},
		{"c", layoutIn{w: 120, h: 40, focus: Sh}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(St, 0, 0, 42, 3), P(Ag, 0, 3, 42, 5), P(Fi, 0, 8, 42, 5), P(Br, 0, 13, 42, 5), P(Co, 0, 18, 42, 5), P(Sh, 0, 23, 42, 13)},
			main:   rect{42, 0, 78, 36}}},
		{"d", layoutIn{w: 200, h: 50, focus: Fi, wantLog: true}, layoutOut{arr: arrSide, side: sideShared,
			panels: []panelRect{P(St, 0, 0, 56, 3), P(Ag, 0, 3, 56, 5), P(Fi, 0, 8, 56, 20), P(Br, 0, 28, 56, 5), P(Co, 0, 33, 56, 5), P(Sh, 0, 38, 56, 3)},
			log:    rect{0, 41, 56, 5}, main: rect{56, 0, 144, 46}}},
		{"e", layoutIn{w: 80, h: 24, focus: Fi}, layoutOut{arr: arrSide, side: sideCollapsed,
			panels: []panelRect{P(St, 0, 0, 30, 1), P(Ag, 0, 1, 30, 1), P(Fi, 0, 2, 30, 15), P(Br, 0, 17, 30, 1), P(Co, 0, 18, 30, 1), P(Sh, 0, 19, 30, 1)},
			main:   rect{30, 0, 50, 20}}},
		{"f", layoutIn{w: 80, h: 24, focus: St}, layoutOut{arr: arrSide, side: sideCollapsed,
			panels: []panelRect{P(St, 0, 0, 30, 3), P(Ag, 0, 3, 30, 13), P(Fi, 0, 16, 30, 1), P(Br, 0, 17, 30, 1), P(Co, 0, 18, 30, 1), P(Sh, 0, 19, 30, 1)},
			main:   rect{30, 0, 50, 20}}},
		{"g", layoutIn{w: 30, h: 12, focus: St}, layoutOut{arr: arrSingle,
			strip: rect{0, 0, 30, 1}, main: rect{0, 1, 30, 7}}},
		{"h", layoutIn{w: 60, h: 20, focus: Ag}, layoutOut{arr: arrStacked, side: sideCollapsed,
			panels: []panelRect{P(St, 0, 0, 60, 1), P(Ag, 0, 1, 60, 6), P(Fi, 0, 7, 60, 1), P(Br, 0, 8, 60, 1), P(Co, 0, 9, 60, 1), P(Sh, 0, 10, 60, 1)},
			main:   rect{0, 11, 60, 5}}},
		{"i", layoutIn{w: 45, h: 18, focus: Co}, layoutOut{arr: arrSingle, side: sideCollapsed,
			panels: []panelRect{P(St, 0, 0, 45, 1), P(Ag, 0, 1, 45, 1), P(Fi, 0, 2, 45, 1), P(Br, 0, 3, 45, 1), P(Co, 0, 4, 45, 9), P(Sh, 0, 13, 45, 1)}}},
		{"j", layoutIn{w: 60, h: 20, focus: St}, layoutOut{arr: arrStacked, side: sideCollapsed,
			panels: []panelRect{P(St, 0, 0, 60, 3), P(Ag, 0, 3, 60, 4), P(Fi, 0, 7, 60, 1), P(Br, 0, 8, 60, 1), P(Co, 0, 9, 60, 1), P(Sh, 0, 10, 60, 1)},
			main:   rect{0, 11, 60, 5}}},
		{"k", layoutIn{w: 120, h: 40, mode: modeFull, focus: St}, layoutOut{arr: arrSide,
			strip: rect{0, 0, 120, 1}, main: rect{0, 1, 120, 35}}},
		{"dock-rail", layoutIn{w: 45, h: 40, focus: Ag, dock: true}, layoutOut{arr: arrStacked, side: sideStrip,
			strip:  rect{0, 0, 45, 1},
			panels: []panelRect{P(Ag, 0, 1, 45, 8)},
			main:   rect{0, 9, 45, 27}}},
	}
	for _, c := range cases {
		c.in.kinds = sixKinds
		got := computeLayout(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}
