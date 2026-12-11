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
	sideShared sideKind = iota // retained for compatibility
	sideCollapsed
	sideStrip
)

const (
	minTermW, minTermH = 30, 8 // under either: arrTooSmall
	stackBelowW        = 80    // 60..79 cols: top/bottom 2-pane stack
	singleBelowW       = 60    // under 60 cols: single focused pane
	stackMinBH         = 12    // minimum body height for stacked 2-pane split
	chromeRows         = 2     // unified top bar + contextual bottom bar
	actBarW            = 3     // far-right VS Code Activity Bar width
	sideMinW, sideMaxW = 30, 46
	logRows            = 5
	logMinBH           = 14 // minimum body height to show the command log drawer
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
	w, h        int         // terminal size in cells
	kinds       []panelKind // one per side panel, in panel order
	focus       panelID     // active sidebar view / panel
	mainFocus   bool        // the left preview pane has focus
	sidebarOpen bool        // true when right sidebar is expanded (Ctrl+B toggles)
	mode        screenMode
	wantLog     bool // the command log is switched on
	dock        bool // compact right-rail Flight Deck layout
}

type layoutOut struct {
	arr    arrangement
	side   sideKind
	panels []panelRect // right sidebar (or top when stacked)
	strip  rect
	log    rect // bottom command log drawer
	main   rect // left preview pane (or bottom when stacked)
	actBar rect // far-right 3-column Activity Bar when wide (>= 80)
}

// computeLayout produces the VS Code Right-Sidebar layout:
// wide (>= 80): [Left Preview] + [Right Sidebar (if open)] + [Far-Right Activity Bar (3 cols)]
// stacked (60..79, bh>=12): [Top Sidebar] / [Bottom Preview] (activity icons move to top bar)
// narrow (<60 or bh<12 or modeFull): single focused pane
func computeLayout(in layoutIn) layoutOut {
	var out layoutOut
	if in.w < minTermW || in.h < minTermH {
		return out
	}
	W, bh := in.w, in.h-chromeRows
	focus := in.focus
	if focus == pStatus {
		focus = pFiles
	}
	if in.wantLog && bh >= logMinBH {
		bh -= logRows
		out.log = rect{0, bh, W, logRows}
	}
	switch {
	case in.mode == modeFull || W < singleBelowW || (W < stackBelowW && bh < stackMinBH):
		out.arr = arrSingle
		if in.mainFocus || !in.sidebarOpen {
			out.main = rect{0, 0, W, bh}
		} else {
			out.panels = []panelRect{{focus, rect{0, 0, W, bh}}}
		}
	case W >= stackBelowW:
		out.arr = arrSide
		remW := W - actBarW
		out.actBar = rect{remW, 0, actBarW, bh}
		if !in.sidebarOpen {
			out.main = rect{0, 0, remW, bh}
			return out
		}
		sw := min(max(remW*35/100, sideMinW), sideMaxW)
		if in.mode == modeHalf {
			sw = remW / 2
		}
		sw = min(sw, remW-12)
		mw := remW - sw
		out.main = rect{0, 0, mw, bh}
		out.panels = []panelRect{{focus, rect{mw, 0, sw, bh}}}
	default:
		out.arr = arrStacked
		if !in.sidebarOpen {
			out.main = rect{0, 0, W, bh}
			return out
		}
		sh := max(bh*35/100, 5)
		if in.dock {
			sh = max(bh*28/100, 5)
		}
		if in.mode == modeHalf {
			sh = max(bh/2, 5)
		}
		sh = min(sh, bh-5)
		out.panels = []panelRect{{focus, rect{0, 0, W, sh}}}
		out.main = rect{0, sh, W, bh - sh}
	}
	return out
}
