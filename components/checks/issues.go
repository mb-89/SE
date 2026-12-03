package checks

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/dlclark/regexp2"
	"kern/v4/cli"
	publiccheck "se/components/public-check"
)

// The issue-numbers check: a tracked file cites no specific issue or pull request (`#<n>`,
// `owner/repo#<n>`, `GH-<n>`, an issue or pull request URL; the public check's TrackerReference,
// which holds commit messages to the same), unless an entry of IssueNumbersAllow gives the
// reason. A retro or a timeline lives on GitHub, never in version control, and a number in a
// tracked file goes stale as the issue moves on. The commit hook runs it (se.toml
// `[commit_checks]`), and so does `se hygiene`.

// IssueNumbersAllow is the check's allow list, in the public check's form for its file entries:
// one entry per line, `<path glob>  # reason` covering every number in the matching files, or
// `<path>:<line>  # reason` covering the numbers on that line only. An entry that covers no
// number is refused, so the list stays true.
const IssueNumbersAllow = "components/checks/issue-numbers-allow"

var (
	allowLine   = regexp.MustCompile(`^(.+):(\d+)$`)
	trackerRefs = regexp2.MustCompile(publiccheck.TrackerReference, 0)
)

type issueAllow struct {
	line     int
	entry    string
	glob     string
	path     string
	pathLine int
	used     bool
}

func (a *issueAllow) covers(path string, line int) bool {
	if a.glob != "" {
		return fnmatch(a.glob, path)
	}
	return a.path == path && a.pathLine == line
}

// parseIssueAllow reads the allow list's text; "" holds no entries.
func parseIssueAllow(text string) ([]*issueAllow, error) {
	var entries []*issueAllow
	for i, raw := range splitLines(text) {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entry, reason, _ := strings.Cut(line, "#")
		entry = strings.TrimSpace(entry)
		if entry == "" || strings.TrimSpace(reason) == "" {
			return nil, couldNot("issue-numbers: %s:%d: write '<path glob>  # reason' or '<path>:<line>  # reason'", IssueNumbersAllow, i+1)
		}
		allow := &issueAllow{line: i + 1, entry: entry, glob: entry}
		if m := allowLine.FindStringSubmatch(entry); m != nil {
			n, _ := strconv.Atoi(m[2])
			allow.glob, allow.path, allow.pathLine = "", m[1], n
		}
		entries = append(entries, allow)
	}
	return entries, nil
}

// checkedFiles are the files the commit records: the tracked files, or where the checkout is no
// repository (the commit hook's copy of the index) every file in it, `.git` and `.se` aside.
func (h *Hygiene) checkedFiles() ([]string, error) {
	files, err := h.Tracked()
	if err == nil {
		return files, nil
	}
	var found []string
	walked := filepath.WalkDir(h.Root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != h.Root && (entry.Name() == ".git" || entry.Name() == ".se") {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() {
			rel, _ := filepath.Rel(h.Root, path)
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	if walked != nil {
		return nil, couldNot("issue-numbers: %v; %v", err, walked)
	}
	return found, nil
}

// mayCite is whether text may hold a tracker reference at all, a cheap test before the regex.
func mayCite(text string) bool {
	return strings.Contains(text, "#") || strings.Contains(strings.ToLower(text), "gh-") ||
		strings.Contains(text, "/issues/") || strings.Contains(text, "/pull")
}

func (h *Hygiene) issueNumbers() ([]string, error) {
	files, err := h.checkedFiles()
	if err != nil {
		return nil, err
	}
	text, err := os.ReadFile(h.file(IssueNumbersAllow))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, couldNot("issue-numbers: %s: %v", IssueNumbersAllow, err)
	}
	allowed, err := parseIssueAllow(string(text))
	if err != nil {
		return nil, err
	}
	remedy := "a tracked file cites no specific issue or pull request: remove it, or allow it in " +
		IssueNumbersAllow + " with its reason"
	var found []string
	for _, name := range files {
		if name == IssueNumbersAllow {
			continue
		}
		data, err := os.ReadFile(h.file(name))
		if err != nil || isBinary(data) || !mayCite(string(data)) {
			continue
		}
		var globs []*issueAllow
		for _, allow := range allowed {
			if allow.glob != "" && allow.covers(name, 0) {
				globs = append(globs, allow)
			}
		}
		runes := []rune(string(data))
		if len(globs) > 0 {
			// A file a glob covers needs only its first number, to show the entry is used.
			if m, _ := trackerRefs.FindRunesMatch(runes); m != nil {
				for _, allow := range globs {
					allow.used = true
				}
			}
			continue
		}
		line, at := 1, 0
		m, _ := trackerRefs.FindRunesMatch(runes)
		for ; m != nil; m, _ = trackerRefs.FindNextMatch(m) {
			for ; at < m.Index; at++ {
				if runes[at] == '\n' {
					line++
				}
			}
			covered := false
			for _, allow := range allowed {
				if allow.covers(name, line) {
					allow.used, covered = true, true
				}
			}
			if !covered {
				found = append(found, fmt.Sprintf("%s:%d: %s: %s", name, line, m.String(), remedy))
			}
		}
	}
	for _, allow := range allowed {
		if !allow.used {
			found = append(found, fmt.Sprintf("%s:%d: %s covers no issue number; remove the entry", IssueNumbersAllow, allow.line, allow.entry))
		}
	}
	return found, nil
}

// IssueNumbersVerb is `se issue-numbers`, the check above on its own, as the commit hook runs it.
var IssueNumbersVerb = cli.Verb{
	Name: "issue-numbers",
	Args: "[--repo DIR]",
	Doc:  "tracked files cite no specific issue or pull request unless " + IssueNumbersAllow + " gives the reason; exit code 0 passed, 1 findings, 2 it could not run",
	Flags: func(fs *flag.FlagSet) {
		fs.String("repo", "", "the checkout or the copy of its index (default: here)")
	},
	Run: func(c *cli.Call) int {
		h := &Hygiene{Root: root(c.String("repo"))}
		h.SE = h.Root
		return Report(context.Background(), h, []string{"issue-numbers"}, c.Stdout)
	},
}
