package processfiles_test

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/process"
)

// ofSE are the words in brackets that name an item of SE itself, such as (F61.g): they say nothing in another project.
var ofSE = regexp.MustCompile(` \([^()]*\b(F\d+|DEC-U\d+)[^()]*\)`)

// boardLists gives the Passes-when list of each chapter, line by line, from the board's text export.
func boardLists(text string) map[string][]string {
	out := map[string][]string{}
	chapter, in := "", false
	for _, l := range strings.Split(text, "\n") {
		line, item := strings.CutPrefix(l, "- ")
		switch m := chapterHead.FindStringSubmatch(l); {
		case strings.HasPrefix(l, "# "):
			chapter, in = "", false
			if m != nil {
				chapter = m[1]
			}
		case strings.HasPrefix(l, "**Passes when**"):
			in = true
		case in && item && chapter != "":
			out[chapter] = append(out[chapter], ofSE.ReplaceAllString(line, ""))
		default:
			in = false
		}
	}
	return out
}

// asked gives what the use id asks for below the heading name.
func asked(t *testing.T, uses []process.Use, id, name string) string {
	t.Helper()
	for _, u := range uses {
		if u.ID == id {
			for _, s := range u.Holds[0].Sections {
				if s.Name == name {
					return s.Says
				}
			}
		}
	}
	t.Fatalf("%s asks for no %q", id, name)
	return ""
}

// Each gate preparation and each gate names every line of the Passes-when list of its chapter, as the board has it: nobody
// has to make the list up.
func TestTheGatesNameTheirLists(t *testing.T) {
	m, fds := process.Installed(process.Full)
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	lists := boardLists(export(t))
	prep := map[string]string{"1": "1.10", "2": "2.4", "3": "3.5", "4": "4.5", "5": "5.7", "6": "6.9", "7": "7.5"}
	if len(lists) != len(prep) {
		t.Fatalf("the board has the lists of %d chapters; want %d", len(lists), len(prep))
	}
	for chapter, id := range prep {
		want := "(" + strings.Join(lists[chapter], "); (") + ")"
		if len(lists[chapter]) < 3 {
			t.Errorf("chapter %s: the list %q is too short", chapter, lists[chapter])
		}
		if got := asked(t, m.Uses(), id, "Passes when"); got != "each of these, with a link to the output that shows it: "+want {
			t.Errorf("%s: %s\nwant %s", id, got, want)
		}
		if got := asked(t, m.Uses(), "gate-"+chapter, "Verify"); got != "one line with its verdict for each of these: "+want {
			t.Errorf("gate-%s: %s\nwant %s", chapter, got, want)
		}
	}
}
