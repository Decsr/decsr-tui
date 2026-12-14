package agent

import (
	"path/filepath"
	"testing"
)

func TestWithin(t *testing.T) {
	sep := string(filepath.Separator)
	root := sep + "r"
	cases := []struct {
		dir, root string
		want      bool
	}{
		{root, root, true},
		{root + sep + "sub", root, true},
		{root + sep + "sub" + sep + "deep", root, true},
		{sep + "rx", root, false},
		{root + sep + ".." + sep + "x", root, false},
		{"", root, false},
		{root, "", false},
		{"", "", false},
		{sep + "a", sep, true},
		{sep, sep, true},
		{root + sep, root, true},
		{root, root + sep, true},
		{sep + "R" + sep + "sub", root, FoldCase()},
	}
	for _, c := range cases {
		if got := Within(c.dir, c.root); got != c.want {
			t.Errorf("Within(%q, %q) = %v, want %v", c.dir, c.root, got, c.want)
		}
	}
}
