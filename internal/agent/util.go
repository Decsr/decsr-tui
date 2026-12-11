package agent

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// OpenSQLiteRO opens an existing SQLite database in strict read-only mode
// with query_only(1) and a 2s busy timeout.
func OpenSQLiteRO(path string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	slash := filepath.ToSlash(path)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash // Windows drive paths (C:/...)
	}
	q := url.Values{}
	q.Add("mode", "ro")
	q.Add("_pragma", "query_only(1)")
	q.Add("_pragma", "busy_timeout(2000)")
	u := url.URL{Scheme: "file", Path: slash, RawQuery: q.Encode()}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// CapStr truncates s to at most maxBytes without splitting a UTF-8 rune,
// appending suffix when truncated.
func CapStr(s string, maxBytes int, suffix string) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + suffix
}

// Truncate cuts s to at most maxRunes runes, appending ellipsis when cut.
func Truncate(s string, maxRunes int, ellipsis string) string {
	if maxRunes <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes == 1 {
		return ellipsis
	}
	return string(r[:maxRunes-1]) + ellipsis
}

// FirstLine returns the trimmed first line of s.
func FirstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// RelPath returns p relative to cwd when p is an absolute path under cwd.
func RelPath(cwd, p string) string {
	if p == "" || cwd == "" || !filepath.IsAbs(p) {
		return p
	}
	rel, err := filepath.Rel(cwd, p)
	if err != nil || strings.HasPrefix(rel, "..") {
		return p
	}
	return rel
}

// CountLines counts the lines in s (0 for empty, accurate with or without trailing newline).
func CountLines(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

// IsRegularFile reports whether path exists and is not a directory.
func IsRegularFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
