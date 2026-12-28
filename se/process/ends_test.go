package processfiles_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/process"
)

// rest gives the parts of the text that none of the words holds.
func rest(text string, words []string) (out []string) {
	words = slices.Clone(words)
	slices.SortFunc(words, func(a, b string) int { return len(b) - len(a) })
	for _, w := range words {
		text = strings.ReplaceAll(text, w, "\n")
	}
	for part := range strings.SplitSeq(text, "\n") {
		if part = strings.TrimSpace(part); regexp.MustCompile(`[\pL\pN]`).MatchString(part) {
			out = append(out, part)
		}
	}
	return out
}

// nothingLeftOut begins the skip row of a step that is always done.
var nothingLeftOut = regexp.MustCompile(`^(No skip\b|Never\.)`)

// What a step says that it gives is asked for at its end, each part of it: the words of its outputs are the words of what it
// must hold, or a question that the person has still to answer: a real one of theirs, never a way to a green test. It is left out only under the words of its own skip row.
func TestTheEndOfAStepAsksForWhatItGives(t *testing.T) {
	m, fds := process.Installed()
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	for _, chapter := range []string{"1", "2", "3", "4", "5", "6", "7"} {
		t.Run("chapter "+chapter, func(t *testing.T) {
			for _, u := range m.Uses() {
				if !strings.HasPrefix(u.ID, chapter+".") {
					continue
				}
				if len(u.Holds) == 0 {
					t.Errorf("%s names no output, so its end asks for nothing", u.ID)
				}
				if u.Model == nil {
					continue
				}
				var asked, skips, open []string
				for _, h := range u.Holds {
					for _, n := range slices.Concat(h.Sections, h.Lines) {
						before, _, _ := strings.Cut(n.Says, ": (") // what comes before a list of the chapter
						asked = append(asked, n.Name, n.Says, before)
					}
					if h.Files != nil {
						asked = append(asked, h.Files.Says)
						for _, n := range h.Files.Parts {
							asked = append(asked, n.Name, n.Says)
						}
					}
					if h.Items != nil {
						asked = append(asked, h.Items.Says)
						for _, n := range h.Items.Labels {
							asked = append(asked, n.Name, n.Says)
						}
					}
					if h.Named != nil {
						asked = append(asked, h.Named.Says)
					}
					for _, p := range h.SkipPart {
						skips = append(skips, p.Rule)
					}
					skips, open = append(skips, h.Skip...), append(open, h.Open...)
				}
				for _, l := range u.Model.Outputs {
					for _, r := range rest(l, asked) {
						if !slices.ContainsFunc(open, func(q string) bool { return strings.Contains(q, r) }) {
							t.Errorf("%s gives %q, and its end does not ask for it", u.ID, r)
						}
					}
				}
				row := strings.Join(u.Model.Skip, " ")
				for _, s := range skips {
					if !strings.Contains(row, s) {
						t.Errorf("%s can be left out when %q, and its skip row says %q", u.ID, s, row)
					}
				}
				switch always := row == "" || nothingLeftOut.MatchString(row); {
				case always && len(skips) > 0:
					t.Errorf("%s can be left out, and its skip row says %q", u.ID, row)
				case !always && len(skips) == 0 && !slices.ContainsFunc(open, func(q string) bool { return strings.Contains(q, row) }):
					t.Errorf("%s has the skip row %q, and its end knows no such rule", u.ID, row)
				}
			}
		})
	}
}
