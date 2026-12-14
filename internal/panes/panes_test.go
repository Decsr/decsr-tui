package panes

import (
	"reflect"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	out := "%1\t1\tclaude\t/r\t1700000000\n" +
		"garbage line\n" +
		"%2\t0\tzsh\t/r/sub dir\tbad\r\n" +
		"x3\t0\tzsh\t/r\t1700000000\n" +
		"%4\t0\tzsh\t/r\n"
	want := []Pane{
		{ID: "%1", Active: true, Command: "claude", Path: "/r", ServerStart: time.Unix(1700000000, 0)},
		{ID: "%2", Active: false, Command: "zsh", Path: "/r/sub dir"},
	}
	if got := parse(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("parse = %+v, want %+v", got, want)
	}
}
