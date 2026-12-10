package tui

// rect is a cell rectangle: origin x, y and size w, h.
type rect struct{ x, y, w, h int }

// panelRect is the rectangle of one side panel.
type panelRect struct {
	id panelID
	rect
}

// arrangement is how the windows share the terminal.
type arrangement int

const (
	arrTooSmall arrangement = iota // under minTermW x minTermH
	arrSingle                      // only the focused window
	arrStacked                     // side panels over the main pane
	arrSide                        // side column left, main pane right
)

// screenMode is the zoom of the screen: normal, half or full.
type screenMode int

const (
	modeNormal screenMode = iota
	modeHalf
	modeFull
)

// sideKind is how the side panels are drawn.
type sideKind int

const (
	sideShared    sideKind = iota // every panel open
	sideCollapsed                 // the focused panel open, the others one-line title rows
	sideStrip                     // one strip row, then the focused panel
)

const (
	minTermW, minTermH = 30, 8 // under either: arrTooSmall
	stackBelowW        = 80    // narrower, and at least shortBelowH tall: arrStacked
	singleBelowW       = 60    // narrower, and under shortBelowH tall: arrSingle
	shortBelowH        = 20
	chromeRows         = 4      // header, notice line, status line, footer
	sideMinW, sideMaxW = 30, 56 // the side column is 35% of the width, clamped to this
	openMin            = 5      // an open panel without focus: 3 content rows
	smallH             = 3      // a small panel without focus
	focusMin           = 10     // the focused panel when every panel is open
	collapsedFocusMin  = 5      // the focused panel under title rows; with less the strip is used
	stackFocusMin      = 6      // stacked: the side section holds the title rows plus this
	logRows            = 5
	logFocusMin        = 16 // the command log shows only while the focused panel keeps this
)

// panelKind is how a side panel takes its height.
type panelKind int

const (
	kindRegular panelKind = iota // openMin rows when open without focus
	kindSmall                    // smallH rows unless it has focus
	kindFixed                    // smallH rows whenever it is open
)

// layoutIn is everything computeLayout reads.
type layoutIn struct {
	w, h      int         // terminal size in cells
	kinds     []panelKind // one per side panel, in panel order
	focus     panelID     // the focused side panel; it owns the main pane while that has focus
	mainFocus bool        // the main pane has focus (scroll mode, staging view, rebase todo)
	mode      screenMode
	wantLog   bool // the command log is switched on
	dock      bool // compact Flight Deck right-rail layout
}

// layoutOut is the rectangles computeLayout returns, in body coordinates.
type layoutOut struct {
	arr    arrangement
	side   sideKind    // how the side panels are drawn
	panels []panelRect // in panel order; h == 1 is a title row, h >= 3 an open panel
	strip  rect        // the one-line panel strip; h == 0 when not shown
	log    rect        // the command log; h == 0 when not shown
	main   rect        // the main pane; w == 0 when not shown
}

// computeLayout places the side panels, the command log and the main pane in
// the body, which is in.w wide and in.h-chromeRows tall. It is pure.
func computeLayout(in layoutIn) layoutOut {
	var out layoutOut
	if in.w < minTermW || in.h < minTermH {
		return out
	}
	W, bh := in.w, in.h-chromeRows
	switch {
	case in.w < stackBelowW && in.h >= shortBelowH:
		out.arr = arrStacked
	case in.w < singleBelowW && in.h < shortBelowH:
		out.arr = arrSingle
	default:
		out.arr = arrSide
	}
	if in.mainFocus && (out.arr == arrSingle || in.mode != modeNormal) {
		out.strip = rect{0, 0, W, 1}
		out.main = rect{0, 1, W, bh - 1}
		return out
	}
	n := len(in.kinds)
	// a focused fixed panel has nothing to show beside its row: where the
	// panels would be alone, the main pane takes the body as in main focus
	if f := int(in.focus); !in.mainFocus && f >= 0 && f < n && in.kinds[f] == kindFixed &&
		(out.arr == arrSingle || in.mode == modeFull) {
		out.strip = rect{0, 0, W, 1}
		out.main = rect{0, 1, W, bh - 1}
		return out
	}
	sec := rect{0, 0, W, bh}
	logOK := false
	shareOK := true
	switch {
	case out.arr == arrSingle || in.mode == modeFull:
		shareOK = false
	case out.arr == arrSide:
		lw := min(max(W*35/100, sideMinW), sideMaxW)
		if in.mode == modeHalf {
			lw = W / 2
		}
		sec = rect{0, 0, lw, bh}
		out.main = rect{lw, 0, W - lw, bh}
		logOK = true
	default:
		sh := max(bh*40/100, n-1+stackFocusMin)
		if in.dock {
			sh = min(max(bh*26/100, collapsedFocusMin+1), max(bh-6, collapsedFocusMin+1))
		}
		if in.mode == modeHalf {
			sh = max(bh/2, n-1+stackFocusMin)
		}
		sec = rect{0, 0, W, sh}
		out.main = rect{0, sh, W, bh - sh}
	}
	focus := int(in.focus)
	if focus < 0 || focus >= n {
		focus = 0
	}

	base := func(i int) int {
		if in.kinds[i] == kindRegular {
			return openMin
		}
		return smallH
	}
	grow := focus
	if in.kinds[focus] == kindFixed {
		for i, k := range in.kinds {
			if k == kindRegular {
				grow = i
				break
			}
		}
	}
	need := focusMin - openMin
	for i := 0; i < n; i++ {
		need += base(i)
	}
	rem := sec.h
	if logOK && in.wantLog && sec.h-logRows >= need-focusMin+logFocusMin {
		rem = sec.h - logRows
		out.log = rect{sec.x, sec.y + rem, sec.w, logRows}
	}

	heights := make([]int, n)
	switch {
	case in.dock && out.arr == arrStacked:
		out.side = sideStrip
		out.strip = rect{sec.x, sec.y, sec.w, 1}
		out.panels = []panelRect{{panelID(focus), rect{sec.x, sec.y + 1, sec.w, rem - 1}}}
		return out
	case shareOK && rem >= need:
		out.side = sideShared
		s, r := 0, 0
		for i := 0; i < n; i++ {
			if i == grow {
				continue
			}
			if in.kinds[i] == kindRegular {
				r++
			} else {
				s++
			}
		}
		u := openMin
		if r > 0 {
			u = max(openMin, (rem/2-smallH*s)/r)
		}
		left := rem
		for i := 0; i < n; i++ {
			if i == grow {
				continue
			}
			heights[i] = smallH
			if in.kinds[i] == kindRegular {
				heights[i] = u
			}
			left -= heights[i]
		}
		heights[grow] = left
	case rem >= n-1+collapsedFocusMin:
		out.side = sideCollapsed
		for i := range heights {
			heights[i] = 1
		}
		heights[focus] = rem - (n - 1)
		if in.kinds[focus] == kindFixed {
			heights[focus] = smallH
			heights[grow] = rem - smallH - (n - 2)
		}
	default:
		out.side = sideStrip
		out.strip = rect{sec.x, sec.y, sec.w, 1}
		out.panels = []panelRect{{panelID(focus), rect{sec.x, sec.y + 1, sec.w, rem - 1}}}
		return out
	}
	y := sec.y
	for i, h := range heights {
		out.panels = append(out.panels, panelRect{panelID(i), rect{sec.x, y, sec.w, h}})
		y += h
	}
	return out
}
