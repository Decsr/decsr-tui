package tui

import (
	"reflect"
	"testing"
)

func P(id panelID, x, y, w, h int) panelRect { return panelRect{id, rect{x, y, w, h}} }

// TestArrangement checks the arrangement chosen for each terminal size.
func TestArrangement(t *testing.T) {
	cases := []struct {
		w, h int
		mode screenMode
		want arrangement
	}{
		{29, 7, modeNormal, arrTooSmall},
		{30, 7, modeNormal, arrTooSmall},
		{29, 8, modeNormal, arrTooSmall},
		{0, 0, modeNormal, arrTooSmall},
		{-1, -1, modeNormal, arrTooSmall},
		{30, 8, modeNormal, arrSingle},
		{59, 24, modeNormal, arrSingle},
		{60, 13, modeNormal, arrSingle}, // bh = 11 < 12
		{60, 14, modeNormal, arrStacked},
		{79, 24, modeNormal, arrStacked},
		{80, 8, modeNormal, arrSide},
		{80, 24, modeNormal, arrSide},
		{120, 32, modeNormal, arrSide},
		{120, 32, modeFull, arrSingle},
	}
	for _, c := range cases {
		out := computeLayout(layoutIn{w: c.w, h: c.h, focus: pSCM, sidebarOpen: true, mode: c.mode})
		if out.arr != c.want {
			t.Errorf("%dx%d mode=%v: arr = %v, want %v", c.w, c.h, c.mode, out.arr, c.want)
		}
		if c.want == arrTooSmall && !reflect.DeepEqual(out, layoutOut{}) {
			t.Errorf("%dx%d: too small but got %+v", c.w, c.h, out)
		}
	}
}

// TestLayoutRects checks exact rectangles across breakpoints and modes.
func TestLayoutRects(t *testing.T) {
	cases := []struct {
		name string
		in   layoutIn
		want layoutOut
	}{
		{
			"wide-120x32-right-sidebar",
			layoutIn{w: 120, h: 32, focus: pSCM, sidebarOpen: true},
			layoutOut{arr: arrSide, main: rect{0, 0, 77, 30}, panels: []panelRect{P(pSCM, 77, 0, 40, 30)}, actBar: rect{117, 0, 3, 30}},
		},
		{
			"wide-120x32-sidebar-closed",
			layoutIn{w: 120, h: 32, focus: pSCM, sidebarOpen: false},
			layoutOut{arr: arrSide, main: rect{0, 0, 117, 30}, actBar: rect{117, 0, 3, 30}},
		},
		{
			"std-80x24",
			layoutIn{w: 80, h: 24, focus: pCommits, sidebarOpen: true},
			layoutOut{arr: arrSide, main: rect{0, 0, 47, 22}, panels: []panelRect{P(pCommits, 47, 0, 30, 22)}, actBar: rect{77, 0, 3, 22}},
		},
		{
			"wide-200x50-capped-side",
			layoutIn{w: 200, h: 50, focus: pAgent, sidebarOpen: true, wantLog: true},
			layoutOut{arr: arrSide, main: rect{0, 0, 151, 43}, panels: []panelRect{P(pAgent, 151, 0, 46, 43)}, actBar: rect{197, 0, 3, 43}, log: rect{0, 43, 200, 5}},
		},
		{
			"stacked-60x24",
			layoutIn{w: 60, h: 24, focus: pSCM, sidebarOpen: true},
			layoutOut{arr: arrStacked, panels: []panelRect{P(pSCM, 0, 0, 60, 7)}, main: rect{0, 7, 60, 15}},
		},
		{
			"stacked-60x24-dock",
			layoutIn{w: 60, h: 24, focus: pAgent, sidebarOpen: true, dock: true},
			layoutOut{arr: arrStacked, panels: []panelRect{P(pAgent, 0, 0, 60, 6)}, main: rect{0, 6, 60, 16}},
		},
		{
			"single-50x20-list",
			layoutIn{w: 50, h: 20, focus: pSCM, sidebarOpen: true},
			layoutOut{arr: arrSingle, panels: []panelRect{P(pSCM, 0, 0, 50, 18)}},
		},
		{
			"single-50x20-main",
			layoutIn{w: 50, h: 20, focus: pSCM, sidebarOpen: true, mainFocus: true},
			layoutOut{arr: arrSingle, main: rect{0, 0, 50, 18}},
		},
		{
			"half-mode-120x32",
			layoutIn{w: 120, h: 32, focus: pSCM, sidebarOpen: true, mode: modeHalf},
			layoutOut{arr: arrSide, main: rect{0, 0, 59, 30}, panels: []panelRect{P(pSCM, 59, 0, 58, 30)}, actBar: rect{117, 0, 3, 30}},
		},
		{
			"full-mode-list",
			layoutIn{w: 120, h: 32, focus: pSCM, sidebarOpen: true, mode: modeFull},
			layoutOut{arr: arrSingle, panels: []panelRect{P(pSCM, 0, 0, 120, 30)}},
		},
		{
			"full-mode-main",
			layoutIn{w: 120, h: 32, focus: pSCM, sidebarOpen: true, mode: modeFull, mainFocus: true},
			layoutOut{arr: arrSingle, main: rect{0, 0, 120, 30}},
		},
	}
	for _, c := range cases {
		got := computeLayout(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

// TestLayoutInvariants sweeps all combinations of width, height, focus, sidebarOpen, mode, and log.
func TestLayoutInvariants(t *testing.T) {
	for w := 30; w <= 220; w += 7 {
		for h := 8; h <= 60; h += 3 {
			for _, sb := range []bool{false, true} {
				for mode := modeNormal; mode <= modeFull; mode++ {
					for _, mf := range []bool{false, true} {
						for _, lg := range []bool{false, true} {
							for _, dk := range []bool{false, true} {
								in := layoutIn{w: w, h: h, focus: pSCM, sidebarOpen: sb, mainFocus: mf, mode: mode, wantLog: lg, dock: dk}
								checkLayout(t, in, computeLayout(in))
							}
						}
					}
				}
			}
		}
	}
}

func checkLayout(t *testing.T, in layoutIn, out layoutOut) {
	t.Helper()
	bh := in.h - chromeRows
	var rects []rect
	if len(out.panels) > 1 {
		t.Fatalf("%+v: expected at most 1 sidebar panel, got %d", in, len(out.panels))
	}
	for _, p := range out.panels {
		if p.h < 3 || p.w < 12 {
			t.Fatalf("%+v: bad panel rect %+v", in, p)
		}
		rects = append(rects, p.rect)
	}
	if out.actBar.w > 0 || out.actBar.h > 0 {
		if out.actBar.w != actBarW || out.actBar.h < 3 {
			t.Fatalf("%+v: bad actBar rect %+v", in, out.actBar)
		}
		rects = append(rects, out.actBar)
	}
	for _, r := range []rect{out.log, out.main} {
		if r.w > 0 && r.h > 0 {
			if r.h < 3 || r.w < 12 {
				t.Fatalf("%+v: bad aux rect %+v", in, r)
			}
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
}
