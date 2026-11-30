package tui

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/git"
)

// hist reads "M:C,F2" as hash M with parents C and F2; "A:" has none.
func hist(specs ...string) []git.Commit {
	var out []git.Commit
	for _, s := range specs {
		h, ps, _ := strings.Cut(s, ":")
		c := git.Commit{Hash: h}
		if ps != "" {
			c.Parents = strings.Split(ps, ",")
		}
		out = append(out, c)
	}
	return out
}

// ownersOf writes the owner of each cell as one digit, "." for -1.
func ownersOf(r laneRow) string {
	var b strings.Builder
	for _, c := range r.cells {
		if c.lane < 0 {
			b.WriteString(".")
		} else {
			b.WriteString(fmt.Sprint(c.lane))
		}
	}
	return b.String()
}

// TestBuildLanes checks the graph rows and cell owners of fixed histories.
func TestBuildLanes(t *testing.T) {
	cases := []struct {
		name   string
		hist   string
		rows   []string
		owners []string
	}{
		{"linear", "C:B B:A A:", []string{"◯", "◯", "◯"}, []string{"0", "0", "0"}},
		{"branch", "C1:P C2:P P:R R:", []string{"◯", "│ ◯", "◯─╯", "◯"}, []string{"0", "0.1", "011", "0"}},
		{"merge", "M:C,F2 F2:F1 F1:B C:B B:A A:",
			[]string{"◯─╮", "│ ◯", "│ ◯", "◯ │", "◯─╯", "◯"},
			[]string{"011", "0.1", "0.1", "0.1", "011", "0"}},
		{"all branches", "M:C,F2 F2:F1 F1:B C:B S:B B:A A:",
			[]string{"◯─╮", "│ ◯", "│ ◯", "◯ │", "│ │ ◯", "◯─┴─╯", "◯"},
			[]string{"011", "0.1", "0.1", "0.1", "0.1.2", "01122", "0"}},
		{"octopus", "O:P1,P2,P3 P1:R P2:R P3:R R:",
			[]string{"◯─┬─╮", "◯ │ │", "│ ◯ │", "│ │ ◯", "◯─┴─╯"},
			[]string{"01122", "0.1.2", "0.1.2", "0.1.2", "01122"}},
		{"crossing", "T1:X T2:Y T3:Z X:W,Z Y:W Z:W W:",
			[]string{"◯", "│ ◯", "│ │ ◯", "◯─│─┤", "│ ◯ │", "│ │ ◯", "◯─┴─╯"},
			[]string{"0", "0.1", "0.1.2", "02122", "0.1.2", "0.1.2", "01122"}},
		{"link to the left", "A1:X M2:Y,X X:R Y:R R:",
			[]string{"◯", "├─◯", "◯ │", "│ ◯", "◯─╯"},
			[]string{"0", "001", "0.1", "0.1", "011"}},
		{"link to the right", "T1:X T2:Y X:R,Y Y:R R:",
			[]string{"◯", "│ ◯", "◯─┤", "│ ◯", "◯─╯"},
			[]string{"0", "0.1", "011", "0.1", "011"}},
		{"two roots", "A2:A1 B2:B1 A1: B1: T:U",
			[]string{"◯", "│ ◯", "◯ │", "  ◯", "◯"},
			[]string{"0", "0.1", "0.1", "..1", "0"}},
		{"cut by the limit", "C:B D:E B:A",
			[]string{"◯", "│ ◯", "◯ │"},
			[]string{"0", "0.1", "0.1"}},
		{"join then fork", "K1:M K2:M M:P,Q Q:P P:",
			[]string{"◯", "│ ◯", "◯─┴─╮", "│   ◯", "◯───╯"},
			[]string{"0", "0.1", "01122", "0...2", "02222"}},
		{"repeated parent", "M:P,P P:", []string{"◯", "◯"}, []string{"0", "0"}},
	}
	if got := buildLanes(nil); len(got) != 0 {
		t.Errorf("buildLanes(nil) has %d rows, want 0", len(got))
	}
	for _, c := range cases {
		rows := buildLanes(hist(strings.Fields(c.hist)...))
		if len(rows) != len(c.rows) {
			t.Errorf("%s: %d rows, want %d", c.name, len(rows), len(c.rows))
			continue
		}
		for i, r := range rows {
			if r.text() != c.rows[i] {
				t.Errorf("%s row %d: text = %q, want %q", c.name, i, r.text(), c.rows[i])
			}
			if o := ownersOf(r); o != c.owners[i] {
				t.Errorf("%s row %d: owners = %q, want %q", c.name, i, o, c.owners[i])
			}
			if r.cells[2*r.col].glyph != "◯" {
				t.Errorf("%s row %d: no ◯ at the commit column %d", c.name, i, r.col)
			}
		}
	}
}

// TestLanesConnect checks, on random histories, that every line leaving a row
// arrives in the next one, and the shape of each row.
func TestLanesConnect(t *testing.T) {
	leave := "│╮┬┤├┼"
	arrive := "│╯┴┤├┼"
	glyphAt := func(r laneRow, x int) string {
		if 2*x < len(r.cells) {
			return r.cells[2*x].glyph
		}
		return " "
	}
	for seed := int64(0); seed < 300; seed++ {
		rng := rand.New(rand.NewSource(seed))
		n := 1 + rng.Intn(40)
		commits := make([]git.Commit, n)
		named := make([]map[string]bool, n+1)
		for i := range commits {
			commits[i].Hash = fmt.Sprintf("h%d", i)
			if i == n-1 {
				continue
			}
			for _, k := range rng.Perm(n + 2 - i)[:rng.Intn(4)] {
				commits[i].Parents = append(commits[i].Parents, fmt.Sprintf("h%d", i+1+k))
			}
		}
		rows := buildLanes(commits)
		if len(rows) != n {
			t.Fatalf("seed %d: %d rows, want %d", seed, len(rows), n)
		}
		// named[i] is the set of hashes named as a parent by commits before i.
		named[0] = map[string]bool{}
		for i := 0; i < n; i++ {
			named[i+1] = map[string]bool{}
			for k := range named[i] {
				named[i+1][k] = true
			}
			for _, p := range commits[i].Parents {
				named[i+1][p] = true
			}
		}
		for i, r := range rows {
			stars, blanks := 0, 0
			for _, c := range r.cells {
				if c.glyph == "◯" {
					stars++
				}
				if (c.glyph == " ") != (c.lane < 0) {
					blanks++
				}
			}
			if stars != 1 || blanks != 0 {
				t.Errorf("seed %d row %d: %d ◯, %d cells with a wrong owner: %q", seed, i, stars, blanks, r.text())
			}
			if strings.HasSuffix(r.text(), " ") {
				t.Errorf("seed %d row %d: trailing blank: %q", seed, i, r.text())
			}
		}
		for i := 0; i+1 < n; i++ {
			a, b := rows[i], rows[i+1]
			width := len(a.cells)/2 + 2
			if w := len(b.cells)/2 + 2; w > width {
				width = w
			}
			for x := 0; x < width; x++ {
				down := strings.Contains(leave, glyphAt(a, x)) && glyphAt(a, x) != " " ||
					x == a.col && len(commits[i].Parents) > 0
				up := strings.Contains(arrive, glyphAt(b, x)) && glyphAt(b, x) != " " ||
					x == b.col && named[i+1][commits[i+1].Hash]
				if down != up {
					t.Errorf("seed %d rows %d,%d column %d: leaves=%v arrives=%v (%q / %q)",
						seed, i, i+1, x, down, up, a.text(), b.text())
				}
			}
		}
	}
}

// TestDrawLanes checks the width of the graph column and the drawn rows.
func TestDrawLanes(t *testing.T) {
	rows := buildLanes(hist(strings.Fields("M:C,F2 F2:F1 F1:B C:B S:B B:A A:")...))
	if got := lanesWidth(rows, 40); got != 5 {
		t.Errorf("lanesWidth(rows, 40) = %d, want 5", got)
	}
	if got := lanesWidth(rows, 14); got != 3 {
		t.Errorf("lanesWidth(rows, 14) = %d, want 3", got)
	}
	if got := lanesWidth(nil, 40); got != 0 {
		t.Errorf("lanesWidth(nil, 40) = %d, want 0", got)
	}
	linear := buildLanes(hist("C:B", "B:A", "A:"))
	if got := lanesWidth(linear, 40); got != 1 {
		t.Errorf("lanesWidth(linear, 40) = %d, want 1", got)
	}
	if got := ansi.Strip(drawLanes(rows[5], 5)); got != "◯─┴─╯" {
		t.Errorf("drawLanes(rows[5], 5) = %q", got)
	}
	if got := ansi.Strip(drawLanes(rows[5], 3)); got != "◯─…" {
		t.Errorf("drawLanes(rows[5], 3) = %q", got)
	}
	if got := ansi.Strip(drawLanes(rows[0], 5)); got != "◯─╮  " {
		t.Errorf("drawLanes(rows[0], 5) = %q", got)
	}
	if got := drawLanes(rows[0], 0); got != "" {
		t.Errorf("drawLanes(rows[0], 0) = %q, want empty", got)
	}
	for w := 1; w <= 8; w++ {
		for i, r := range rows {
			if got := lenW(drawLanes(r, w)); got != w {
				t.Errorf("row %d at width %d: %d cells", i, w, got)
			}
		}
	}
	var specs []string
	for i := 0; i < 10; i++ {
		specs = append(specs, fmt.Sprintf("t%d:p%d", i, i))
	}
	ten := buildLanes(hist(specs...))
	if got := lanesWidth(ten, 25); got != 5 {
		t.Errorf("ten lanes: lanesWidth = %d, want 5", got)
	}
	last := ansi.Strip(drawLanes(ten[len(ten)-1], 5))
	if !strings.HasSuffix(last, "…") {
		t.Errorf("ten lanes: last row %q does not end with …", last)
	}
}
