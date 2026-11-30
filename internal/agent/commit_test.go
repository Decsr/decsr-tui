package agent

import (
	"reflect"
	"strings"
	"testing"
)

func cmd(command, output string) Activity {
	a := Activity{Kind: KindCommand, State: StateDone, Detail: command + "\n\n" + output, OutAt: len(command) + 2}
	if output == "" {
		a.Detail, a.OutAt = command, 0
	}
	return a
}

func TestCommitHashes(t *testing.T) {
	long := "0123456789abcdef0123456789abcdef01234567"
	tests := []struct {
		name, command, output string
		want                  []string
	}{
		{"plain", `git commit -m "x"`, "[main eb3ae7a] x\n 1 file changed, 1 insertion(+)", []string{"eb3ae7a"}},
		{"root commit", `git add -A && git commit -m first`, "[main (root-commit) d4cd0a3] first", []string{"d4cd0a3"}},
		{"branch with a slash", `git commit -m third`, "[feat/x-y 17fef0c] third", []string{"17fef0c"}},
		{"detached", `git commit -m fourth`, "[detached HEAD 9aa817c] fourth", []string{"9aa817c"}},
		{"brackets in the subject", `git commit -m "fix [JIRA-1] thing"`, "[main 2ed6536] fix [JIRA-1] thing", []string{"2ed6536"}},
		{"two commits", `git commit -m a && git commit --amend -m b`, "[main 1111111] a\n 1 file changed\n[main 2222222] b", []string{"1111111", "2222222"}},
		{"git with options", `git -C sub -c user.name=x commit -m y`, "[main abcdef1] y", []string{"abcdef1"}},
		{"output after other text", `git commit -m z`, "Exit code: 0\nOutput:\n[main abc1234] z", []string{"abc1234"}},
		{"a long hash", `git commit -m z`, "[main " + long + "] z", []string{long}},
		{"quoted in the message", "git commit -F - <<'EOF'\nfix\n\n[main abc1234] was wrong\nEOF", "[main def5678] fix", []string{"def5678"}},
		{"not git commit", `echo "[main abc1234] x"`, "[main abc1234] x", nil},
		{"cherry-pick", `git cherry-pick 17fef0c`, "[main 3827607] third", nil},
		{"quiet", `git commit -q -m x`, "", nil},
		{"no commit line", `git commit -m x`, "nothing to commit, working tree clean", nil},
		{"line does not start it", `git commit -m x`, "created [main abc1234] x", nil},
		{"too short a hash", `git commit -m x`, "[main abc12] x", nil},
	}
	for _, tc := range tests {
		got := CommitHashes(cmd(tc.command, tc.output))
		if !reflect.DeepEqual(got, tc.want) && !(len(got) == 0 && len(tc.want) == 0) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCommitHashesNotRecorded(t *testing.T) {
	out := "[main eb3ae7a] x"
	for name, a := range map[string]Activity{
		"still running": {Kind: KindCommand, State: StateRunning, Detail: "git commit -m x"},
		"an edit step":  {Kind: KindEdit, State: StateDone, Detail: "git commit -m x\n\n" + out, OutAt: len("git commit -m x") + 2},
		"OutAt too big": {Kind: KindCommand, State: StateDone, Detail: "git commit -m x\n\n" + out, OutAt: 1000},
		"empty":         {},
	} {
		if got := CommitHashes(a); len(got) != 0 {
			t.Errorf("%s: got %v", name, got)
		}
	}
	if got := CommitHashes(cmd("git commit -m x", strings.Repeat("[main eb3ae7a] x\n", 2))); len(got) != 1 {
		t.Errorf("each hash once: %v", got)
	}
}
