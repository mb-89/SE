package land

import (
	"regexp"
	"strings"

	sio "se/internal/io"
)

// NoteLine is the trailer of a commit that changes something a person notices: its value is the line of the release notes
// (CK5.5). The merge commit of an issue has it, with the issue at the end, and se-flow writes it: "Release-Note: <one sentence> (<ID>)".
const NoteLine = "Release-Note"

// notes gives the release notes of the commits since the last tag, which come newest first: one line for each NoteLine,
// the oldest first, then an empty line; "" for none. An issue has one line, its newest. A commit that git revert took back
// has none.
func notes(since []sio.Commit) string {
	issue := regexp.MustCompile(` \(([^()\s]+)\)$`)
	reverts := regexp.MustCompile(`(?m)^This reverts commit ([0-9a-f]{40,64})\b`)
	out := ""
	gone, told := map[string]bool{}, map[string]bool{}
	for _, c := range since {
		if gone[c.ID] {
			continue
		}
		if m := reverts.FindStringSubmatch(c.Message); m != nil {
			gone[m[1]] = true
		}
		mine := ""
		for _, t := range c.Trailers {
			if t.Key != NoteLine || t.Value == "" {
				continue
			}
			of := t.Value
			if m := issue.FindStringSubmatch(t.Value); m != nil {
				of = m[1]
			}
			if !told[of] {
				told[of] = true
				mine += "- " + strings.TrimSpace(t.Value) + "\n"
			}
		}
		out = mine + out
	}
	if out != "" {
		out += "\n"
	}
	return out
}
