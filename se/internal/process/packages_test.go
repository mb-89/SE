package process

import (
	"maps"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/testkit/outputs"
	"se/internal/work/state"
)

// A package of work is a file, from 6.4 to 7.3, and the plan has one place for the backlog. So no word in a text makes a package, hides one or
// answers for one, however an agent writes it. The words are those of the installed process.
//
// serves: F61.i, F57.a
func TestWhatIsAPackageOfWork(t *testing.T) {
	holds, good := map[string][]msg.Hold{}, map[string]string{}
	for _, u := range installedUses(t) {
		holds[u.ID] = u.Holds
		for n, h := range u.Holds {
			outputs.Write(h, "out"+strings.Repeat("-more", n)+".md", func(p, text string) { good[p] = text })
		}
	}
	const cards, plan, design, build, merge = "ch6/work-packages/", "ch6/work-plan/out.md", "ch7/design-input/", "ch7/build/", "ch7/output-and-merge/"
	backlog := func(text string) string { // the good plan with this below its heading "Backlog"
		before, after, _ := strings.Cut(good[plan], "## Backlog\n")
		_, rest, _ := strings.Cut(after, "\n## ")
		return before + "## Backlog\n\n" + text + "\n\n## " + rest
	}
	put := func(text string) map[string]string {
		return map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: backlog(text)}
	}
	const form = `write each one as a line of its own: "W3: <why>"`
	three := map[string]string{cards + "W2.md": good[cards+"W1.md"], cards + "W3.md": good[cards+"W1.md"], plan: strings.Replace(good[plan], "This is W1.", "This is W1. Then W3, and W2 last.", 1)}
	two := map[string]string{cards + "W2.md": good[cards+"W1.md"]} // a second package that nobody began
	under := func(text, heading, now string) string {              // the text with now below its heading
		before, after, ok := strings.Cut(text, "## "+heading+"\n")
		if !ok {
			t.Fatalf("no heading %q", heading)
		}
		_, rest, _ := strings.Cut(after, "\n## ")
		return before + "## " + heading + "\n\n" + now + "\n\n## " + rest
	}
	spike := under(under(good[cards+"W1.md"], "Files", "none"), "Tests", "none")
	why := under(under(good[cards+"W1.md"], "Files", "None, the trial is thrown away."), "Tests", "none: nothing stays")
	noCode := under(under(good[build+"W1.md"], "Code", "none"), "Test command", "none")
	noCommand := under(good[build+"W1.md"], "Test command", "none")
	noTests := under(good[design+"W1.md"], "Tests", "none")
	for name, c := range map[string]struct {
		step  string
		files map[string]string // beside or in place of the good ones; "" takes a file away
		want  string            // a part of what is missing; "" for nothing
	}{
		"one package, done":                        {"7.3", nil, ""},
		"one that nobody began":                    {"7.1", two, "ch7/design-input/ has no file for the next one, W2.md"},
		"a wrapped line that begins with it":       {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], design + "W1.md": good[design+"W1.md"] + "\nThe reader is needed by\nW2: Change: the page. Tests: ten.\n"}, "no file for the next one, W2.md"},
		"a table with it":                          {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], design + "out.md": "| W2 | Change: the page |\n|---|---|\n"}, "no file for the next one, W2.md"},
		"away with a reason":                       {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: backlog("- **W2**: nobody asks for it")}, ""},
		"away with only labels":                    {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: backlog("W2: Stream: core. Waits for: W1.")}, ""}, // the reviewer of the gate judges the words
		"away with nothing":                        {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: backlog("- W2:")}, `ch6/work-plan/ has W2 below "Backlog" with no word why`},
		"away under another heading":               {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: good[plan] + "\n## Notes\n\nW2: backlogged, nobody asks for it\n"}, "no file for the next one, W2.md"},
		"away in a code block":                     {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: backlog("none\n\n```\nW2: nobody asks for it\n```")}, "no file for the next one, W2.md"},
		"the whole plan says backlogged":           {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: "---\nstate: backlogged\nreason: next year\n---\n\n" + good[plan]}, "no file for the next one, W2.md"},
		"a card with no Does":                      {"6.4", map[string]string{cards + "W1.md": strings.Replace(good[cards+"W1.md"], "## Does", "## What", 1)}, `ch6/work-packages/W1.md has no heading "Does"`},
		"a card with no Does is a package":         {"7.1", map[string]string{cards + "W2.md": "It shows the page.\n"}, "no file for the next one, W2.md"},
		"no card at all":                           {"6.4", map[string]string{cards + "W1.md": ""}, "ch6/work-packages/ has no file W1.md"},
		"small letters":                            {"7.1", map[string]string{cards + "w2.md": good[cards+"W1.md"], design + "w2.md": good[design+"W1.md"], merge + "W1.md": good[merge+"W1.md"]}, ""},
		"a package that the plan does not place":   {"6.7", two, `ch6/work-plan/ does not name W2 of ch6/work-packages/ below "Streams", and puts it into no backlog below "Backlog"`},
		"a package that another one waits for":     {"6.7", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: good[plan] + "\n## Notes\n\nW1 waits for: W2\n"}, "does not name W2 of ch6/work-packages/"},
		"designed and not built":                   {"7.2", map[string]string{cards + "W2.md": good[cards+"W1.md"], design + "W2.md": good[design+"W1.md"], build + "W1.md": good[build+"W1.md"] + "\n- W2: Code: it shows an empty file\n"}, "ch7/build/ has no file W2.md"},
		"a merge with no commit":                   {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], outputs.Commit, "not merged", 1)}, `W1.md names no commit below "Merge"`},
		"a short name of a commit":                 {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], outputs.Commit, "ab12", 1)}, ""},
		"every package is away, for the design":    {"7.1", map[string]string{plan: backlog("W1: next year"), design + "W1.md": "", design + "out.md": ""}, ""},
		"every package is away, for the build":     {"7.2", map[string]string{plan: backlog("W1: next year"), build + "W1.md": "", build + "out.md": "", "src/out-more.md": ""}, ""},
		"every package is away, for the merge":     {"7.3", map[string]string{plan: backlog("W1: next year"), merge + "W1.md": "", merge + "out.md": ""}, ""},
		"an honest none below each that can be so": {"7.3", map[string]string{merge + "out.md": "## Green points\n\nnone\n"}, ""},
		"an honest none in the plan":               {"6.7", map[string]string{plan: strings.Replace(backlog("none"), "## Hand-offs\n\n", "## Hand-offs\n\nnone\n\n## Old\n\n", 1)}, ""},
		"away with a sign":                         {"7.1", put("- W2: -"), `has W2 below "Backlog" with no word why`},
		"away with a full stop, in the plan":       {"6.7", put("W2: ."), `has W2 below "Backlog" with no word why`},
		"away with a short reason":                 {"6.7", put("W2: next year"), ""},
		"away with the reason on the next line":    {"7.1", put("- W2:\n  nobody asks for it, and W1 does the same\n"), ""},
		"away with a sign before the reason":       {"6.7", put("W2 - nobody asks"), form},
		"away in a numbered list":                  {"6.7", put("1. W2: nobody asks"), form},
		"away in a table":                          {"6.7", put("| W2 | nobody asks |"), form},
		"away in small letters":                    {"6.7", put("w2: nobody asks"), form},
		"two away on one line":                     {"6.7", put("W1: next year; W2: nobody asks"), form},
		"two away with one reason":                 {"6.7", put("- W1, W2: nobody asks"), form},
		"away in a sentence":                       {"6.7", put("We leave out W2 for now."), form},
		"away in bold, with the colon inside":      {"6.7", put("- **W2:** nobody asks"), ""},
		"away with a star as the point":            {"7.1", put("* W2: nobody asks"), ""},
		"the backlog ends with its file":           {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: good[plan] + "\n## Backlog\n\nnone\n", "ch6/work-plan/z.md": "W2: nobody asks for it\n"}, "no file for the next one, W2.md"},
		"a backlog in a second file of the plan":   {"7.1", map[string]string{cards + "W2.md": good[cards+"W1.md"], "ch6/work-plan/z.md": "## Backlog\n\nW2: nobody asks for it\n"}, ""},
		"a package in a folder of its own":         {"6.4", map[string]string{cards + "core/W9.md": good[cards+"W1.md"]}, "ch6/work-packages/core/W9.md is in a folder of its own, where SE does not count it: move it to ch6/work-packages/"},
		"a build in a folder of its own":           {"7.2", map[string]string{build + "core/W1.md": good[build+"W1.md"]}, "ch7/build/core/W1.md is in a folder of its own"},
		"the next one in the order of the plan":    {"7.1", three, "no file for the next one, W3.md: A blessed design input on the work item page; also open: W2"},
		"half a build of one that is away":         {"7.2", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: backlog("W2: next year"), build + "W2.md": "## Code\n\nhalf\n"}, ""},
		"half a build of one that waits":           {"7.2", map[string]string{cards + "W2.md": good[cards+"W1.md"], cards + "W3.md": good[cards+"W1.md"], "ch7/when-stuck/out.md": "## Parked packages\n\nW2\n", build + "W2.md": "## Code\n\nhalf\n", design + "W3.md": good[design+"W1.md"], build + "W3.md": good[build+"W1.md"]}, ""},
		"half a build of one that is under way":    {"7.2", map[string]string{cards + "W2.md": good[cards+"W1.md"], design + "W2.md": good[design+"W1.md"], build + "W2.md": "## Code\n\nhalf\n"}, `ch7/build/W2.md has no heading "Result"`},
		"a commit in capital letters":              {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], outputs.Commit, "ABC1234", 1)}, ""},
		"a finding that goes into one package":     {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], "## Goes into\n\n", "## Goes into\n\nW3\n\n## Old\n\n", 1)}, ""},
		"no learnings":                             {"7.2", map[string]string{build + "W1.md": strings.Replace(good[build+"W1.md"], "## Learnings\n\n", "## Learnings\n\nnone\n\n## Old\n\n", 1)}, ""},
		"a spike first, with a result and no code": {"7.2", map[string]string{cards + "W1.md": spike, build + "W1.md": noCode, build + "out.md": "Test command: none\n", "src/out-more.md": ""}, ""},
		"a spike first, whose nones have a reason": {"7.2", map[string]string{cards + "W1.md": why, build + "W1.md": noCode, "src/out-more.md": ""}, ""},
		"a spike first, with nones and no tests":   {"7.1", map[string]string{cards + "W1.md": why, design + "W1.md": noTests}, ""},
		"a card whose none names a file":           {"7.2", map[string]string{cards + "W1.md": under(why, "Files", "None, but src/app.py stays."), build + "W1.md": noCode}, `ch7/build/W1.md says none below "Code"`},
		"a package with code and no test command":  {"7.2", map[string]string{build + "W1.md": noCommand}, `ch7/build/W1.md says none below "Test command"`},
		"a spike first, with no result":            {"7.2", map[string]string{cards + "W1.md": spike, build + "W1.md": under(noCode, "Result", "none"), build + "out.md": "Test command: none\n", "src/out-more.md": ""}, `ch7/build/W1.md says too little below "Result"`},
		"a spike first, which names no tests":      {"7.1", map[string]string{cards + "W1.md": spike, design + "W1.md": noTests}, ""},
		"a package with files that has no code":    {"7.2", map[string]string{build + "W1.md": noCode}, `ch7/build/W1.md says none below "Code", and ch6/work-packages/W1.md does not say none for its files and its tests`},
		"a package with files and no tests named":  {"7.1", map[string]string{design + "W1.md": noTests}, `ch7/design-input/W1.md says none below "Tests", and ch6/work-packages/W1.md does not say none for its files and its tests`},
		"a card with files and no tests":           {"7.2", map[string]string{cards + "W1.md": under(good[cards+"W1.md"], "Tests", "none"), build + "W1.md": noCode, "src/out-more.md": ""}, "src/ says nothing"},
		"a package with code after a spike":        {"7.2", map[string]string{cards + "W1.md": spike, build + "W1.md": noCode, cards + "W2.md": good[cards+"W1.md"], design + "W2.md": good[design+"W1.md"], build + "W2.md": good[build+"W1.md"], "src/out-more.md": ""}, "src/ says nothing"},
		"a green point that nobody speaks of":      {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], "## Green points", "## Other points", 1)}, `ch7/output-and-merge/W1.md has no heading "Green points"`},
		"a spike with no contract":                 {"6.4", map[string]string{cards + "W1.md": strings.Replace(good[cards+"W1.md"], "## Contracts\n\n", "## Contracts\n\nnone\n\n## Old\n\n", 1)}, ""},
	} {
		f := files.NewFake(files.Rules{})
		all := maps.Clone(good)
		maps.Copy(all, c.files)
		for p, text := range all {
			if text != "" {
				_ = f.Seed(p, []byte(text))
			}
		}
		got, err := state.Missing(holds[c.step], f)
		said := strings.Join(got, "\n")
		if err != nil || c.want == "" && said != "" || !strings.Contains(said, c.want) {
			t.Errorf("%s: %q; want %q (%v)", name, said, c.want, err)
		}
		if want, runs, err := state.TestRuns(holds["7.2"], f); err != nil || (len(runs) == 0) != (strings.HasPrefix(name, "every package is away") || strings.HasPrefix(name, "a spike first")) {
			t.Errorf("%s: the tests are %q %v (%v)", name, want, runs, err)
		}
	}
}

// The tests of chapter 6 are green when chapter 7 ends, and SE runs them itself: with the command that ran them when they were red. A package that
// the person put into the backlog has no code, so its tests can be left out: by a command that says which, and for such a package alone.
//
// serves: F61.i, F57.b
func TestTheTestsOfThePlanAreGreenAtTheEnd(t *testing.T) {
	var holds []msg.Hold
	good := map[string]string{}
	for _, u := range installedUses(t) {
		if u.ID == "7.5" {
			holds = u.Holds
		}
		for n, h := range u.Holds {
			outputs.Write(h, "out"+strings.Repeat("-more", n)+".md", func(p, text string) { good[p] = text })
		}
	}
	const cards, plan, prep = "ch6/work-packages/", "ch6/work-plan/z.md", "ch7/gate-prep/out.md"
	const away = "## Backlog\n\nW2: nobody asks for it\n"
	for name, c := range map[string]struct {
		plan, prep, want string
	}{
		"nothing in the backlog":                 {"", "Test command: make few\nLeft out: tests/two_test.py, W2\n", "make all"},
		"a package in the backlog, and no word":  {away, "Test command: none\nLeft out: none\n", "make all"},
		"a package in the backlog, named":        {away, "Test command: make few\nLeft out: tests/two_test.py of W2\n", "make few"},
		"another package named":                  {away, "Test command: make few\nLeft out: tests/two_test.py of W1\n", "make all"},
		"a command that says not what it leaves": {away, "Test command: make few\nLeft out: none\n", "make all"},
		"every package is in the backlog":        {away + "- W1: next year\n", "Test command: none\nLeft out: none\n", ""},
	} {
		f := files.NewFake(files.Rules{})
		for p, text := range good {
			_ = f.Seed(p, []byte(text))
		}
		_ = f.Seed("ch6/package-verification/out.md", []byte("Test command: make all\n"))
		_ = f.Seed(cards+"W2.md", []byte(good[cards+"W1.md"]))
		if c.plan != "" {
			_ = f.Seed(plan, []byte(c.plan))
		}
		_ = f.Seed(prep, []byte(c.prep))
		want, command, err := state.TestCommand(holds, f)
		if err != nil || command != c.want || c.want != "" && want != "pass" {
			t.Errorf("%s: %q %q (%v), want %q to pass", name, want, command, err, c.want)
		}
		if in := map[string]string{"make all": "ch6/package-verification/", "make few": "ch7/gate-prep/"}[c.want]; in != "" && fileOf(t, holds, f) != in {
			t.Errorf("%s: the command stands in %q, want %q", name, fileOf(t, holds, f), in)
		}
	}
}

// fileOf gives the file with the one test command that counts now.
func fileOf(t *testing.T, holds []msg.Hold, f *files.Fake) string {
	t.Helper()
	_, runs, err := state.TestRuns(holds, f)
	if err != nil || len(runs) != 1 {
		t.Fatalf("%v, %v", runs, err)
	}
	return runs[0].File
}
