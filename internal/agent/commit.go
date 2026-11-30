package agent

import "regexp"

var (
	gitCommitCmd = regexp.MustCompile(`(?m)\bgit\b[^\n]*\bcommit\b`)
	commitLineRe = regexp.MustCompile(`(?m)^\[[^\n]*? ([0-9a-f]{7,40})\](?: |$)`)
)

// CommitHashes are the abbreviated hashes of the commits a command step made:
// the commit lines ("[main eb3ae7a] subject") in the recorded output of a
// command that ran git commit, in order, each once. None for any other step.
func CommitHashes(a Activity) []string {
	if a.Kind != KindCommand || a.OutAt <= 0 || a.OutAt > len(a.Detail) {
		return nil
	}
	if !gitCommitCmd.MatchString(a.Detail[:a.OutAt]) {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range commitLineRe.FindAllStringSubmatch(a.Detail[a.OutAt:], -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}
