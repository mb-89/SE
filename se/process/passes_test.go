package processfiles_test

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/process"
	processfiles "se/process"
)

// ofSE are the IDs of items of SE itself in brackets, such as (F61.g) and (no estimate, DEC-U26): they say nothing in another
// project. What else stands in the brackets stays.
var ofSE = regexp.MustCompile(`,? ?\b(F\d+(\.[a-z])?|DEC-U\d+)\b`)

// byTool is the board's mark of a line that a tool of SE checks: another project may have none.
var byTool = regexp.MustCompile(` \(tools?\)`)

// elsewhere gives the lines of the board that speak of SE itself, and what they say for any project. These differ on purpose.
var elsewhere = map[string]string{
	// chapter 6
	"each story row has its usage and expected result, and runs through the runner":                                "each story row has its usage and expected result, and runs as a test",
	"each message type has one owner, a version and examples; both sides agree, and no contract runs past the hub": "each kind of message between the parts has one owner, a version and examples; both sides agree, and no part reaches another past the ways they agreed on",
	"every note has a disposition; trace, cases, RAID, reuse and plan exit 0":                                      "every note has a disposition; the checks of the trace, the test cases, the risks, the reuse and the plan find nothing open",
	// chapter 7
	"no block-list use outside its module; no code region that traces to nothing":                                     "what the design allows in one part only is used in no other part; no code that traces to nothing",
	"every parked item and question is answered by the person, or carried to chapter 8 as a named gap":                "every parked item and question is answered by the person, or carried on as a named gap",
	"no test or contract changed during the work except through a change request (tool: diff against the gate 6 tag)": "no test or contract changed since gate 6 except through a change request",
}

// noMarks gives a line of the board without the IDs and the marks.
func noMarks(l string) string {
	return byTool.ReplaceAllString(strings.ReplaceAll(ofSE.ReplaceAllString(l, ""), " ()", ""), "")
}

// plain gives a line of the board as any project can answer it.
func plain(l string) string {
	l = noMarks(l)
	if to, ok := elsewhere[l]; ok {
		return to
	}
	return l
}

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
			out[chapter] = append(out[chapter], plain(line))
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

// Each gate preparation and each gate names every line of the Passes-when list of its chapter, as the board has it or as elsewhere says it:
// nobody has to make the list up.
func TestTheGatesNameTheirLists(t *testing.T) {
	m, fds := process.Installed(process.Full)
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	board := export(t)
	var bares []string
	for _, l := range strings.Split(board, "\n") {
		bares = append(bares, noMarks(l))
	}
	for l := range elsewhere {
		if !slices.Contains(bares, "- "+l) {
			t.Errorf("the board has no line %q", l)
		}
	}
	lists := boardLists(board)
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

// A project can have chapters and rounds of its own: a chapter with no list is asked for in general words, one with a list by
// its lines, and the person's own words for a round stay.
func TestTheGatesOfAProjectsOwnChapter(t *testing.T) {
	m, fds := process.Load(ownProcess(t, `package model

passes: "9": ["the lamp is lit", "the door is shut"]
uses: {
	"8.1":    #GatePrep & {with: chapter: 8}
	"gate-8": #Gate & {with: {chapter: 8, rounds: [{name: "Verify", says: "look at it with your own eyes"}]}, inputs: ["8.1"]}
	"9.1":    #GatePrep & {with: chapter: 9}
	"gate-9": #Gate & {with: chapter: 9, inputs: ["9.1"]}
}
`))
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	for _, c := range []struct{ id, name, want string }{
		{"8.1", "Passes when", "each item of the chapter's list, with a link to the output that shows it"},
		{"gate-8", "Verify", "look at it with your own eyes"},
		{"9.1", "Passes when", "each of these, with a link to the output that shows it: (the lamp is lit); (the door is shut)"},
		{"gate-9", "Verify", "one line with its verdict for each of these: (the lamp is lit); (the door is shut)"},
	} {
		if got := asked(t, m.Uses(), c.id, c.name); got != c.want {
			t.Errorf("%s: %q; want %q", c.id, got, c.want)
		}
	}
}

// ownProcess gives the full process with one more file.
func ownProcess(t *testing.T, own string) fs.FS {
	t.Helper()
	out := fstest.MapFS{"own.cue": {Data: []byte(own)}}
	err := fs.WalkDir(processfiles.Full, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(processfiles.Full, p)
		out[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
