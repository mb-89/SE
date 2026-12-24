package contracts

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/contract"
	"se/internal/msg/wiring"
	"se/internal/resolve"
)

// C1 (MSG2): the contracts have one source: every CUE file that declares #values or #requests is the shared file, or the contract.cue or
// the examples.cue of a module. What a spike measured with (ch5/*/spikes) is no contract.
func TestContractsHaveOneSource(t *testing.T) {
	declares := regexp.MustCompile(`(?m)^#(values|requests):`)
	found := 0
	err := filepath.WalkDir(repo.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repo.Root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if n := d.Name(); rel != "." && strings.HasPrefix(n, ".") || n == "node_modules" || n == "testdata" || strings.HasPrefix(rel, "ch5/") && n == "spikes" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(p) != ".cue" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil || !declares.Match(b) {
			return err
		}
		found++
		if rel != ContractsSource && !(strings.HasPrefix(rel, "se/") && (d.Name() == "examples.cue" || d.Name() == "contract.cue")) {
			t.Errorf("%s declares contracts too; their one source is %s with the contract.cue and the examples.cue of each module", rel, ContractsSource)
		}
		return nil
	})
	if err != nil || found < 2 {
		t.Fatalf("%d files declare contracts: %v", found, err)
	}
}

// The errors of the contracts are those of the list, and each of the list is still there (KnownPath).
func TestNoNewContractFault(t *testing.T) {
	fresh, gone := Sort(Check(load(t)), known(t))
	for _, f := range fresh {
		t.Errorf("a new error in the contracts: %s", f)
	}
	for _, g := range gone {
		t.Errorf("%s: this error is gone; run go run ./tests/contracts/write in se/, which takes it out: %s", KnownPath, g)
	}
}

// C5 (MSG2): the view shows the members of a family, each with the examples of its writer, and not the family.
func TestViewListsMembers(t *testing.T) {
	b, err := View(load(t))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Values, Requests map[string]struct{ Examples map[string]json.RawMessage }
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if _, ok := v.Values["findings/*"]; ok {
		t.Error("the view lists the family findings/*; want its members")
	}
	if ex := v.Values["findings/sentinel"].Examples; len(ex) != 1 || ex["a link that names no item"] == nil {
		t.Errorf("findings/sentinel has the examples %v; want its own one", slices.Collect(maps.Keys(ex)))
	}
	if len(v.Requests) == 0 {
		t.Error("the view lists no request")
	}
}

// small is a source with one value and one request that keep every rule of examples and stories.
func small(t *testing.T, edit func(cue string) string, mods func(yaml string) string) Source {
	t.Helper()
	cue := `
types: {finding: {}, action: {}, verdict: {}}
values: "item/changed": {type: "finding", default: {}, commands: ["status"], actions: ["change an item"]
	examples: "one": {from: {story: "story-01", line: "se status"}}
	examples: "two": {from: {story: "story-01", line: "Page: change an item"}}}
requests: "work/bless": {asks: "action", answers: "verdict", reserved: true, commands: ["bless"], actions: []
	examples: "a bless": {acts: true, ask: {proof: "click"}, writes: ["item/changed"], outside: {"project-files": {}}, from: {story: "story-01", line: "se bless"}}
	errors: "no proof": {refuses: true, ask: {proof: "none"}}}
not_commands: {}
choices: []
open: []
`
	yaml := `template: manifest/1
element: items
short: itm
title: Items
io: {project-files: the texts}
outside: {project-files: {}}
ports:
  out: {port: out finding, name: item/changed}
  bless: {port: "answer action verdict", name: work/bless}
---
template: manifest/1
element: pages
short: pag
title: Pages
proof: [click]
ports:
  in: {port: in finding, name: item/changed}
  ask: {port: "call action verdict", name: work/bless}
`
	var files []contract.File
	for i, m := range strings.Split(mods(yaml), "---\n") {
		files = append(files, contract.File{Name: []string{"se/internal/items/module.yaml", "se/internal/pages/module.yaml"}[i], Src: m})
	}
	s, err := Parse([]byte(edit(cue)), files)
	if err != nil {
		t.Fatal(err)
	}
	s.Stories = map[string]string{"story-01": "```shell\nse status\nse bless\n```\n```page\nPage: change an item\n```\n"}
	return s
}

// C3 (MSG2): each check finds the one thing that breaks its rule, and says it.
func TestCheckFindsEachFault(t *testing.T) {
	same := func(s string) string { return s }
	swap := func(old, now string) func(string) string {
		return func(s string) string {
			if !strings.Contains(s, old) {
				t.Fatalf("the small source has no %q", old)
			}
			return strings.Replace(s, old, now, 1)
		}
	}
	texts := func(s Source) (out []string) {
		for _, f := range Check(s) {
			out = append(out, f.Text)
		}
		return out
	}
	clean := texts(small(t, same, same))
	for _, f := range clean {
		if !strings.HasPrefix(f, "reserved act ") { // the small source has one act of F64.a, not all
			t.Errorf("the small source breaks a rule: %s", f)
		}
	}
	story := func(text string) func(*Source) {
		return func(s *Source) { s.Stories["story-01"] += text }
	}
	for name, c := range map[string]struct {
		cue, yaml func(string) string
		then      func(*Source)
		want      []string
	}{
		"a command of a story reaches no name":     {then: story("`se nothing`"), want: []string{`story-01.md: the command "nothing" reaches no name`}},
		"a page action reaches no name":            {then: story("```page\nPage: dance\nflow: open the file\n```\n"), want: []string{`story-01.md: the page action "Page: dance" reaches no name`}},
		"a story line has no example":              {then: story("```shell\nse status --all\n```\n"), want: []string{`item/changed: the story line "se status --all" (story-01) has no example or error case`}},
		"a command is in no story":                 {then: func(s *Source) { s.Stories["story-01"] = strings.Replace(s.Stories["story-01"], "se bless\n", "", 1) }, want: []string{`the command "bless" (work/bless) is in no story`, `work/bless example "a bless": from "se bless" (story-01) is no story line that reaches work/bless`}},
		"an act is not reserved":                   {cue: swap("reserved: true", "reserved: false"), want: []string{"reserved act bless: work/bless is not marked reserved"}},
		"nobody but the agent sends proof":         {yaml: swap("proof: [click]\n", ""), want: []string{"work/bless: a reserved act, but no caller other than the agent sends proof", `work/bless example "a bless": no caller other than the agent sends the proof "click"`}},
		"no caller sends the proof of an example":  {yaml: swap("proof: [click]", "proof: [word]"), want: []string{`work/bless example "a bless": no caller other than the agent sends the proof "click"`}},
		"no example meets act":                     {cue: swap("acts: true, ", ""), want: []string{"work/bless: a reserved act, but no example meets act"}},
		"a given value with no port":               {cue: swap("acts: true, ", `acts: true, given: {"item/changed": {}}, `), want: []string{`work/bless example "a bless": given item/changed, but items has no in port for it`}},
		"a call with no port":                      {cue: swap("acts: true, ", `acts: true, calls: [{name: "x/y"}], `), want: []string{`work/bless example "a bless": calls x/y, but items has no call port for it`}},
		"a step that the module does not answer":   {cue: swap("acts: true, ", `acts: true, before: [{name: "x/y"}], `), want: []string{`work/bless example "a bless": the step x/y is not answered by items`}},
		"a write with no port":                     {cue: swap(`writes: ["item/changed"]`, `writes: ["x/y"]`), want: []string{`work/bless example "a bless": writes x/y, but items has no out port for it`}},
		"an outside thing that is not in the io":   {cue: swap(`outside: {"project-files": {}}`, `outside: {git: {}}`), want: []string{`work/bless example "a bless": the outside thing git is not in the io of items`}},
		"an example from a line that is not there": {cue: swap(`line: "se bless"`, `line: "se bles"`), want: []string{`work/bless example "a bless": from "se bles" (story-01) is no story line that reaches work/bless`, `work/bless: the story line "se bless" (story-01) has no example or error case`}},
		"an error case with the inputs of an example": {cue: swap(`errors: "no proof": {refuses: true, ask: {proof: "none"}}`, `errors: "no proof": {refuses: true, outside: {"project-files": {}}, ask: {proof: "click"}}`),
			want: []string{`work/bless error case "no proof": its ask meets assume, and its inputs equal an example`}},
		"an outside thing that no module touches": {yaml: swap("outside: {project-files: {}}", "outside: {project-files: {}, clock: {}}"), want: []string{`the outside thing "clock" is touched by no module`}},
		"a type that is not defined":              {cue: swap("verdict: {}}", "}"), want: []string{"the type verdict is not defined"}},
		"a type that no name carries":             {cue: swap("verdict: {}}", "verdict: {}, extra: {}}"), want: []string{"the type extra is defined, and no name carries it"}},
		"a value with no default":                 {cue: swap("default: {}, ", ""), want: []string{"the value item/changed has no built-in value (default)"}},
		"a name with no example":                  {cue: swap(`errors: "no proof": {refuses: true, ask: {proof: "none"}}}`, "}\nvalues: \"item/new\": {type: \"finding\", default: {}, commands: [], actions: []}"), yaml: swap("  bless:", "  new: {port: out finding, name: item/new}\n  bless:"), want: []string{"item/new: no reader or caller", "item/new: no example"}},
		"a reader relies on what no one says":     {yaml: swap("name: item/changed}\n  ask", "name: item/changed, relies: [cause]}\n  ask"), want: []string{"unmet: pages.in relies on cause of item/changed, which no example carries"}},
	} {
		t.Run(name, func(t *testing.T) {
			if c.cue == nil {
				c.cue = same
			}
			if c.yaml == nil {
				c.yaml = same
			}
			s := small(t, c.cue, c.yaml)
			if c.then != nil {
				c.then(&s)
			}
			var got []string
			for _, f := range texts(s) {
				if !slices.Contains(clean, f) {
					got = append(got, f)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

// A new error is refused, a known one is told, and a known one that is gone leaves the list. A warning is no error.
func TestSort(t *testing.T) {
	fresh, gone := Sort([]Fault{{Text: "old"}, {Text: "new"}, {Text: "told", Warning: true}}, Known([]byte("# a comment\nold\r\nwas\n")))
	if !slices.Equal(fresh, []string{"new"}) || !slices.Equal(gone, []string{"was"}) {
		t.Errorf("fresh %q, gone %q", fresh, gone)
	}
}

// C4 (MSG2): a changed contract keeps the one of the last release: its asks are still taken, and a new answer or value
// meets the old promise.
func TestKeeps(t *testing.T) {
	source := func(assume, ask, guarantee, answer, invariant, then string) Source {
		t.Helper()
		src := `
#requests: "a/ask": {assume: ` + assume + `, guarantee: ` + guarantee + `}
#values: "a/value": {invariant: ` + invariant + `}
types: {action: {}, answer: {}}
values: "a/value": {type: "answer", default: {}, examples: v: then: ` + then + `}
requests: "a/ask": {asks: "action", answers: "answer", examples: r: {ask: ` + ask + `, answer: ` + answer + `}}
`
		s, err := Parse([]byte(src), []contract.File{
			{Name: "se/internal/items/module.yaml", Src: "template: manifest/1\nelement: items\nshort: itm\ntitle: Items\nports:\n  out: {port: out answer, name: a/value}\n  ans: {port: \"answer action answer\", name: a/ask}\n"}})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	old := source("{n: int}", "{n: 1}", "{ok: bool}", "{ok: true}", "{k: int}", "{k: 1}")
	for name, c := range map[string]struct {
		now  Source
		want string // the beginning of the one fault; "" for none
	}{
		"nothing changed":           {old, ""},
		"it takes more than before": {source("{n: int | string}", `{n: "x"}`, "{ok: bool}", "{ok: true}", "{k: int}", "{k: 1}"), ""},
		"it takes an old ask no more": {source("{n: string}", `{n: "x"}`, "{ok: bool}", "{ok: true}", "{k: int}", "{k: 1}"),
			`a/ask: the released example "r" breaks assume, so the type needs a new major version: `},
		"an answer breaks the old promise": {source("{n: int}", "{n: 1}", "{ok: string}", `{ok: "yes"}`, "{k: int}", "{k: 1}"),
			`a/ask: the example "r" with the released contract breaks guarantee, so the type needs a new major version: `},
		"a value breaks the old promise": {source("{n: int}", "{n: 1}", "{ok: bool}", "{ok: true}", "{k: string}", `{k: "x"}`),
			`a/value: the example "v" with the released contract breaks invariant, so the type needs a new major version: `},
	} {
		got, err := Keeps(old, c.now)
		if err != nil {
			t.Fatal(err)
		}
		if c.want == "" && len(got) == 0 || c.want != "" && len(got) == 1 && strings.HasPrefix(got[0], c.want) {
			continue
		}
		t.Errorf("%s: %q; want %q", name, got, c.want)
	}
}

// MOD1.4: each name stands in the contract.cue of the module that answers or writes it, and the shared file names a family alone.
func TestEachNameStandsWithItsOwner(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	owner := map[string]string{} // a folder of code -> its module
	for _, m := range ms {
		for _, d := range m.Code {
			owner[d] = m.Element
		}
	}
	a, n := regexp.MustCompile(`(?m)^#(?:values|requests): "([^"]+)"`), 0
	for _, m := range a.FindAllStringSubmatch(msg.ContractsCUE, -1) {
		if !wiring.IsFamily(m[1]) {
			t.Errorf("%s has the name %s; want it in the contract.cue of its module", msg.Contracts, m[1])
		}
	}
	w := load(t).Wiring
	for _, f := range contract.Own() {
		for _, m := range a.FindAllStringSubmatch(f.Src, -1) {
			n++
			if lead, _ := w.Lead(m[1]); lead.Instance != owner[path.Dir(f.Name)] {
				t.Errorf("%s has the name %s of the module %s", f.Name, m[1], lead.Instance)
			}
		}
	}
	if n < 50 {
		t.Errorf("only %d names", n)
	}
}
