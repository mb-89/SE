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
	two := map[string]string{cards + "W2.md": good[cards+"W1.md"]} // a second package that nobody began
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
		"a package that the plan does not place":   {"6.7", two, `ch6/work-plan/ below "Streams" or "Backlog" does not name W2 of ch6/work-packages/`},
		"a package that another one waits for":     {"6.7", map[string]string{cards + "W2.md": good[cards+"W1.md"], plan: good[plan] + "\n## Notes\n\nW1 waits for: W2\n"}, "does not name W2"},
		"designed and not built":                   {"7.2", map[string]string{cards + "W2.md": good[cards+"W1.md"], design + "W2.md": good[design+"W1.md"], build + "W1.md": good[build+"W1.md"] + "\n- W2: Code: it shows an empty file\n"}, "ch7/build/ has no file W2.md"},
		"a merge with no commit":                   {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], outputs.Commit, "not merged", 1)}, `W1.md names no commit below "Merge"`},
		"a short name of a commit":                 {"7.3", map[string]string{merge + "W1.md": strings.Replace(good[merge+"W1.md"], outputs.Commit, "ab12", 1)}, ""},
		"every package is away, for the design":    {"7.1", map[string]string{plan: backlog("W1: next year"), design + "W1.md": "", design + "out.md": ""}, ""},
		"every package is away, for the build":     {"7.2", map[string]string{plan: backlog("W1: next year"), build + "W1.md": "", build + "out.md": "", "src/out-more.md": ""}, ""},
		"every package is away, for the merge":     {"7.3", map[string]string{plan: backlog("W1: next year"), merge + "W1.md": "", merge + "out.md": ""}, ""},
		"an honest none below each that can be so": {"7.3", map[string]string{merge + "out.md": "## Green points\n\nnone\n"}, ""},
		"an honest none in the plan":               {"6.7", map[string]string{plan: strings.Replace(backlog("none"), "## Hand-offs\n\n", "## Hand-offs\n\nnone\n\n## Old\n\n", 1)}, ""},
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
		if want, command, err := state.TestCommand(holds["7.2"], f); err != nil || (command == "") != strings.HasPrefix(name, "every package is away") {
			t.Errorf("%s: the tests are %q %q (%v)", name, want, command, err)
		}
	}
}
