package sentinel_test

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"se/internal/checks/store"
	sentinelpart "se/internal/sentinel/part"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/app"
	"se/internal/cli"
	"se/internal/hub"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/land"
	"se/internal/learn"
	retrospect "se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/sedoc/part"
	"se/internal/sentinel"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/hubkit"
	"se/internal/testsel/byhand"
	testselpart "se/internal/testsel/part"
	"se/internal/vc"
	"se/internal/vc/idform"
	"se/std"
)

// The block list of a module: what an agent must not do by hand because a command of the module does it. Each command states
// its part (by-hand in the manifest): the sentinel rules that judge the act, each at its own level, or why no rule does.

// unstated gives the commands of the manifest m whose part of the block list is missing or wrong: no part, a rule of
// another module, a rule that neither refuses nor warns, or one whose remedy does not name the command.
func unstated(m *resolve.Manifest) (out []string) {
	rules := map[string]resolve.Rule{}
	for _, r := range m.Rules {
		rules[r.Name] = r
	}
	for _, c := range m.Commands {
		if c.ByHand == nil {
			out = append(out, c.Name+": no by-hand; remedy: name the rules that refuse the act by hand (refused-by), or say why none does (free)")
			continue
		}
		for _, name := range c.ByHand.RefusedBy {
			switch r, ok := rules[name]; {
			case !ok:
				out = append(out, c.Name+": "+name+" is no sentinel rule of "+m.Element)
			case r.Level != resolve.LevelBlock && r.Level != "warning":
				out = append(out, c.Name+": "+name+" neither refuses nor warns: its level is "+r.Level)
			case !strings.Contains(strings.ReplaceAll(r.Remedy, "_", " "), "se "+c.Name) && !strings.Contains(r.Remedy, "/se:cfg set"): // a person types that one
				out = append(out, c.Name+": the remedy of "+name+" does not name the command: "+r.Remedy)
			}
		}
	}
	return out
}

func builtin(t *testing.T) []*resolve.Manifest {
	t.Helper()
	ms, err := loaded()
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

// serves: F26.e, F8.b
func TestEachModuleStatesItsBlockList(t *testing.T) {
	n := 0
	for _, m := range builtin(t) {
		n += len(m.Commands)
		for _, s := range unstated(m) {
			t.Errorf("se/internal/%s/module.yaml: %s", m.Element, s)
		}
	}
	if n == 0 {
		t.Fatal("no command")
	}
	sample := &resolve.Manifest{Element: "sample", Rules: []resolve.Rule{{Name: "a.hand", Level: "off", Remedy: "se a"}, {Name: "b.hand", Level: "block", Remedy: "ask"}},
		Commands: []resolve.Command{{Name: "none"}, {Name: "a", ByHand: &resolve.ByHand{RefusedBy: []string{"a.hand", "gone"}}},
			{Name: "b", ByHand: &resolve.ByHand{RefusedBy: []string{"b.hand"}}}, {Name: "c", ByHand: &resolve.ByHand{Free: "it only reads"}}}}
	if got := unstated(sample); len(got) != 4 {
		t.Errorf("the sample has 4 faults, found %q", got)
	}
}

// blocked is a project on the branch work with one commit that main lacks, a remote, and the parts that the ways need.
func blocked(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: part.Owners(files.Owners(resolve.BuiltinTable().Owners)), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", []byte("project: {}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	g.Clock = c
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	g.InitBare("/r/origin.git")
	_ = g.AddRemote("origin", "/r/origin.git")
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("notes/a.md", []byte("A note.\n"))
	if _, err := g.CommitAll("work: a note", false); err != nil {
		t.Fatal(err)
	}
	m := hubkit.Machine(t, c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hubkit.Open(t, m, c) })
	t.Cleanup(h.Close)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	return sio.IO{Calls: testselpart.Calls(), Files: tree, VCS: g, Harness: harness.NewFake(nil), Programs: p, Clock: c, OS: osdoor.NewFake("linux"),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj", Hub: h}, tree, g
}

// byAgent answers the tool call of the agent.
func byAgent(t *testing.T, x sio.IO, tool string, input map[string]any) cli.Answer {
	t.Helper()
	b, _ := json.Marshal(input)
	return Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj", Args: string(b)})
}

func bash(t *testing.T, x sio.IO, line string) cli.Answer {
	return byAgent(t, x, "Bash", map[string]any{"command": line})
}

// done fails the test when the way of SE did not do its work.
func done(t *testing.T, a cli.Answer) {
	t.Helper()
	if a.Kind != cli.Done {
		t.Fatalf("the way of SE is refused too: %+v", a)
	}
}

const matrix = "docs/transport.md"

// document makes a document of SE.
func document(t *testing.T, x sio.IO) *part.Service {
	t.Helper()
	s := &part.Service{Service: sedoc.Service{Files: x.Files, Std: std.FS}, Clock: x.Clock}
	inst := map[string]any{"title": "Which pump?"}
	if _, err := s.Create(&msg.Request{Kind: sedoc.CreateName, Actor: "agent",
		Args: map[string]any{"template": "pugh", "path": matrix, "state": sedoc.Draft, "instance": inst}}); err != nil {
		t.Fatal(err)
	}
	return s
}

// judged says whether a rule refuses the act, or warns of it by its own level.
func judged(a cli.Answer) bool { return a.Kind == cli.Refusal || len(a.Warnings) > 0 }

func holds(t *testing.T, x sio.IO, p, text string) {
	t.Helper()
	if b, err := x.Files.Read(p); err != nil || !strings.Contains(string(b), text) {
		t.Errorf("%s holds %q (%v); want %q, as the act by hand had written", p, b, err, text)
	}
}

// serves: F26.e, F8.b
// No refusal leaves an agent with no way: each rule of the block list judges the act by hand at its own level, and the command that it
// names does what the act did. The rules that only warn are those of the list warns. A rule with no row here fails the test.
func TestEachBlockedActHasItsWay(t *testing.T) {
	schema := state.NewSchema(store.Settings(), map[string]any{"process.size": "small", "release.branch": "release", "release.build": "", "release.artifacts": "", "release.pages": "", "release.places": ""})
	report := ".se/retros/retro-1/retro.yaml"
	rows := map[string]struct {
		line string // the act of the agent in the shell
		test string // or the test elsewhere that shows the way, for one that needs a whole world of its own
		edit string // or the file that its tool Edit changes
		way  func(t *testing.T, x sio.IO, g *vcs.Fake)
	}{
		"git.push-dev": {line: "git push origin work:main", way: func(t *testing.T, x sio.IO, g *vcs.Fake) {
			done(t, (land.Land{Tests: testselpart.Tests{}}).PushWork(x, schema, "", install.Verify))
			if b, err := g.Show("origin/main", "notes/a.md"); err != nil || string(b) != "A note.\n" {
				t.Errorf("the remote's main has %q, %v", b, err)
			}
		}},
		"git.push-release": {line: "git push origin main:release", way: func(t *testing.T, x sio.IO, g *vcs.Fake) { releases(t, x, g, schema) }},
		"release.record": {edit: ".se/releases/0.1.0.yaml", way: func(t *testing.T, x sio.IO, g *vcs.Fake) {
			releases(t, x, g, schema)
			if b, err := g.Show("v0.1.0", ".se/releases/0.1.0.yaml"); err != nil || !strings.Contains(string(b), "version: 0.1.0") {
				t.Errorf("the record: %q, %v", b, err)
			}
		}},
		"settings.files": {edit: "se.yaml", way: func(t *testing.T, x sio.IO, _ *vcs.Fake) { // the person types se cfg set
			h := hubkit.New(t, settings.ModuleName)
			stop, err := (&settings.Service{Port: h.Port(), Files: x.Files}).Serve(x.Clock)
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			if _, err := h.Ask(settings.SetName, &msg.Request{Kind: settings.SetName, Actor: "person", Proof: "shell prompt",
				Args: map[string]any{"key": "rule.chk-035.level", "value": "warning", "scope": "project", "why": "a test"}}); err != nil {
				t.Fatal(err)
			}
			holds(t, x, "se.yaml", "rule.chk-035.level")
		}},
		"ids.ledger": {line: "echo REQ-AAAAA >> .se/ids.local", way: func(t *testing.T, x sio.IO, _ *vcs.Fake) {
			ids, err := vc.Take(vc.Workspace{Files: x.Files, VCS: x.VCS, By: vc.ModuleName, Used: func(string, []string) ([]string, int, error) { return nil, 0, nil }}, "REQ", 1, "")
			if err != nil || len(ids) != 1 {
				t.Fatalf("%v, %v", ids, err)
			}
			holds(t, x, idform.Ledger, ids[0])
		}},
		"docs.by-hand": {edit: matrix, way: func(t *testing.T, x sio.IO, _ *vcs.Fake) {
			if _, err := (&part.Service{Service: sedoc.Service{Files: x.Files, Std: std.FS}, Clock: x.Clock}).Patch(&msg.Request{Kind: sedoc.PatchName, Actor: "agent",
				Args: map[string]any{"path": matrix, "patch": []any{map[string]any{"op": "replace", "path": "/title", "value": "Which pump of the two?"}}}}); err != nil {
				t.Fatal(err)
			}
			holds(t, x, matrix, "title: Which pump of the two?")
		}},
		"tests.direct": {line: "go test ./...", test: "../testsel/affected_test.go"},
		"retro.report": {edit: report, way: func(t *testing.T, x sio.IO, _ *vcs.Fake) {
			_, ds, err := learn.Decisions(x.Files)
			if err != nil || len(ds) == 0 {
				t.Fatalf("no decision: %v", err)
			}
			if _, _, err := learn.Decide(x, retrospect.ByPerson, retrospect.Rows(1, ds), []retrospect.Said{{URL: "https://example.org/1", Body: "1 yes, with a short name", At: x.Clock.Now()}}); err != nil {
				t.Fatal(err)
			}
			holds(t, x, report, "with a short name")
		}},
	}
	var rules []string
	for _, m := range builtin(t) {
		for _, c := range m.Commands {
			if c.ByHand != nil {
				rules = append(rules, c.ByHand.RefusedBy...)
			}
		}
	}
	slices.Sort(rules)
	if rules = slices.Compact(rules); !slices.Equal(rules, slices.Sorted(maps.Keys(rows))) {
		t.Fatalf("the block lists have the rules %q, the rows here %q: a blocked act needs a row that shows its way", rules, slices.Sorted(maps.Keys(rows)))
	}
	warns := []string{"docs.by-hand", "tests.direct"}
	ids := map[string]string{}
	for _, m := range builtin(t) {
		for _, r := range m.Rules {
			ids[r.Name] = r.ID
		}
	}
	for name, r := range rows {
		t.Run(name, func(t *testing.T) {
			x, tree, g := blocked(t)
			document(t, x)
			if name == "retro.report" {
				x.Harness.(*harness.Fake).Chats = map[string][]string{"c1": { // a step that took all the time gives a decision
					`{"type":"assistant","uuid":"u1","timestamp":"2026-01-08T08:00:00Z","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"make all"}}]}}`,
					`{"type":"user","uuid":"u2","timestamp":"2026-01-08T08:09:00Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`}}
				var out strings.Builder
				if code := app.Run([]string{"retro"}, strings.NewReader(""), &out, &out, x, testselpart.Tests{}); code != 0 {
					t.Fatalf("se retro: %s", out.String())
				}
				judged := "- {class: Slow checks, what: the texts, evidence: a note, decision: {today: all, criteria: [{key: k, label: K, weight: 1}], " +
					"ways: [{name: One, action: a, marks: {k: 1}}, {name: Two, action: b, marks: {k: 2}}]}}"
				if code := app.Run([]string{"retro", "--findings", judged}, strings.NewReader(""), &out, &out, x, testselpart.Tests{}); code != 0 {
					t.Fatalf("se retro --findings: %s", out.String())
				}
			}
			act := func() cli.Answer {
				if r.line != "" {
					return bash(t, x, r.line)
				}
				return byAgent(t, x, "Edit", map[string]any{"file_path": "/w/proj/" + r.edit, "old_string": "a", "new_string": "b"})
			}
			said := map[string]func(cli.Answer) bool{
				"block": func(a cli.Answer) bool {
					return a.Kind == cli.Refusal && strings.HasPrefix(a.Note.Cause, name+": ") && a.Note.Remedy != ""
				},
				"warning": func(a cli.Answer) bool {
					return a.Kind == cli.Done && len(a.Warnings) == 1 && strings.Contains(a.Warnings[0].Cause, name) && strings.Contains(a.Warnings[0].Remedy, "se")
				},
				"off": func(a cli.Answer) bool { return a.Kind == cli.Done && len(a.Warnings) == 0 },
			}
			level := "block"
			if slices.Contains(warns, name) {
				level = "warning"
			}
			if a := act(); !said[level](a) {
				t.Fatalf("the act by hand: %+v; want %s, with a remedy", a, level)
			}
			was, _ := x.Files.Read("se.yaml")
			for level, says := range said { // the project sets each one alone
				_ = tree.Seed("se.yaml", []byte("project: {}\nrule."+ids[name]+".level: {value: \""+level+"\", why: a test}\n"))
				if a := act(); !says(a) {
					t.Errorf("the project sets %s: %+v", level, a)
				}
			}
			for other, id := range ids { // and no other rule moves it: git.push-dev follows the rule that it is a part of
				if other == name || !slices.Contains(rules, other) {
					continue
				}
				_ = tree.Seed("se.yaml", []byte("project: {}\nrule."+id+".level: {value: \"off\", why: a test}\n"))
				if a := act(); !said[level](a) {
					t.Errorf("the project sets %s to off: %+v; want %s for %s", other, a, level, name)
				}
			}
			_ = tree.Seed("se.yaml", was)
			if r.test != "" {
				if b, err := os.ReadFile(r.test); err != nil || !strings.Contains(string(b), "go test") {
					t.Errorf("%s does not show the way: %v", r.test, err)
				}
				return
			}
			r.way(t, x, g)
		})
	}
}

// releases does se release with the yes of a person.
func releases(t *testing.T, x sio.IO, g *vcs.Fake, schema state.Schema) {
	t.Helper()
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	a := (land.Land{Tests: testselpart.Tests{}}).Release(x, schema, cli.Term{In: strings.NewReader("y\n"), Out: &out}, install.Verify)
	done(t, a)
	if _, err := g.Head("origin/release"); err != nil || !strings.Contains(a.Result, "pushed release") {
		t.Fatalf("%+v, %v\n%s", a, err, out.String())
	}
}

// follows is Git whose default branch follows origin, as a clone has it.
type follows struct{ *vcs.Fake }

func (follows) DefaultBranch() (branch, remote string, err error) { return "main", "origin", nil }

// serves: F8.b
// The act by hand is free where the command cannot do it, and reading is always free.
func TestWhatTheToolCannotDoIsFree(t *testing.T) {
	x, tree, g := blocked(t)
	document(t, x)
	g.InitBare("/r/mirror.git")
	_ = g.AddRemote("mirror", "/r/mirror.git")
	free := func(why string, a cli.Answer) {
		t.Helper()
		if a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v; want it free", why, a)
		}
	}
	free("main follows none of two remotes, so se push knows none", bash(t, x, "git push origin work:main"))
	x.VCS = follows{g}
	free("se push does not push to a second remote", bash(t, x, "git push mirror main"))
	if a := bash(t, x, "git push origin work:main"); a.Kind != cli.Refusal {
		t.Errorf("the remote of se push: %+v", a)
	}
	free("an old retro that goes", bash(t, x, "rm -r .se/retros/retro-1"))
	free("a document that moves", bash(t, x, "mv "+matrix+" docs/b.md"))
	free("a document that goes", bash(t, x, "rm "+matrix))
	for _, line := range []string{"cat " + matrix, "grep pump " + matrix, "cat se.yaml .se/ids.local", "git log origin/main", "git fetch origin", "ls .se/releases .se/retros"} {
		free("a read", bash(t, x, line))
	}
	for _, line := range []string{"Remove-Item " + matrix, "Move-Item " + matrix + " docs/b.md", "Rename-Item " + matrix + " b.md", "Remove-Item -Recurse .se/retros/retro-1"} {
		free("PowerShell", byAgent(t, x, "PowerShell", map[string]any{"command": line}))
	}
	for _, line := range []string{"git checkout main -- .se/releases/0.1.0.yaml", "rm .se/ids.local", "rm -rf .se/retros"} {
		free("no command of SE does it", bash(t, x, line))
	}
	page := map[string]any{"file_path": "/w/proj/" + matrix}
	edit := func(tool string, more map[string]any) cli.Answer {
		in := maps.Clone(page)
		maps.Copy(in, more)
		return byAgent(t, x, tool, in)
	}
	now, _ := tree.Read(matrix)
	free("a paragraph below the block", edit("Write", map[string]any{"content": string(now) + "\nAsk the supplier.\n"}))
	free("a paragraph below the block", edit("Edit", map[string]any{"old_string": "\n```\n", "new_string": "\n```\n\nAsk the supplier.\n"}))
	for name, more := range map[string]map[string]any{
		"the data":               {"old_string": "title: Which pump?", "new_string": "title: Which valve?"},
		"the head":               {"old_string": "state: draft", "new_string": "state: complete"},
		"the data and a word":    {"old_string": "title: Which pump?", "new_string": "title: Which valve?\n```\n\nWords.\n\n```se:pugh"},
		"a second block of data": {"old_string": "\n```\n", "new_string": "\n```\n\n```se:pugh\ntitle: b\n```\n"},
	} {
		if a := edit("Edit", more); !judged(a) {
			t.Errorf("an edit of %s: %+v; want it judged", name, a)
		}
	}
	for _, line := range []string{"rm " + matrix + "; cat a.txt > " + matrix, "mv " + matrix + " /tmp/se/t; sed s/a/b/ /tmp/se/t > " + matrix} {
		if a := bash(t, x, line); !judged(a) {
			t.Errorf("%s: %+v; want it judged: the file is written again", line, a)
		}
	}
	free("a read", byAgent(t, x, "Read", map[string]any{"file_path": "/w/proj/" + matrix}))
	whole, _ := tree.Read(matrix)
	for name, text := range map[string]string{ // se doc patch keeps the words and the comments (keep), so a change of the data goes through it here too
		"a text of the person":  string(whole) + "\n## Notes\n\nAsk the supplier.\n",
		"a comment in the data": strings.Replace(string(whole), "title:", "# the short one\ntitle:", 1),
	} {
		_ = tree.Seed(matrix, []byte(text))
		if a := edit("Edit", map[string]any{"old_string": "title: Which pump?", "new_string": "title: Which valve?"}); !judged(a) {
			t.Errorf("an edit of the data beside %s: %+v; want it judged", name, a)
		}
		free("words beside "+name, edit("Write", map[string]any{"content": text + "\nMore.\n"}))
	}
	for name, text := range map[string]string{
		"a merge that is open":  "<<<<<<< HEAD\n---\nse:\n",
		"a wrong value":         "---\nse:\n  template: se-std/pugh@1.0.0\n  id: DO-AAAAA\n  state: complete\n---\n\n```se:pugh\ntitle: 3\n```\n",
		"a template of nobody":  "---\nse:\n  template: acme/x@1.0.0\n  id: DO-AAAAA\n  state: draft\n---\n\n```se:x\ntitle: a\n```\n",
		"a file with no block":  "# A page\n\nText.\n",
		"an example of a block": "# How\n\n```se:pugh\ntitle: a\n```\n",
	} {
		_ = tree.Seed(matrix, []byte(text))
		free("se doc patch cannot change "+name, byAgent(t, x, "Write", map[string]any{"file_path": "/w/proj/" + matrix, "content": "x"}))
	}
}

// A part of SE that does not run leaves the act by hand free.
func TestACommandThatNobodyAnswersBlocksNothing(t *testing.T) {
	x, _, _ := blocked(t)
	at := guardPlace(x)
	for _, c := range []struct {
		request string
		up      bool
		free    bool
	}{{"doc/patch", true, false}, {"doc/patch", false, true}, {"push/package", false, false}, {"", false, false}} { // se push, and a command with no request, need no other part
		why := sentinelpart.HandWay(x, step(c.request), at, byhand.Why, func(string) bool { return c.up })
		if (why != "") != c.free {
			t.Errorf("%s, answered %v: %q; want free %v", c.request, c.up, why, c.free)
		}
	}
}

func guardPlace(x sio.IO) sentinel.Place { return sentinel.Place{IO: x} }

func step(request string) sentinel.Step {
	return sentinel.Step{Does: []resolve.Command{{Name: "x", Request: request}}}
}

// serves: F8.b
// A line that only names a blocked act passes, and one that hides the act does not. What the sentinel cannot read, a script
// file, stays free: SE sees its call and not its text.
func TestTheBlockListReadsTheActAndNotTheWords(t *testing.T) {
	x, tree, _ := blocked(t)
	document(t, x)
	_ = tree.Seed("push.sh", []byte("git push origin work:main\n"))
	for _, line := range []string{
		`grep -rn "git push origin main" docs`, `git log --grep "se.yaml"`, `git commit -m "say that git push origin main is refused"`,
		`echo "edit .se/ids.local and ` + matrix + `"`, `git diff -- se.yaml ` + matrix, `sed -n 1,9p se.yaml`, `head ` + matrix + ` | tee /tmp/se/a.txt`,
		`git push origin work`, `git push -u origin work`, `cp ` + matrix + ` /tmp/se/b.md`, `git add ` + matrix, `git switch main`, "bash push.sh",
	} {
		if a := bash(t, x, line); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v; want it free", line, a)
		}
	}
	free := byAgent(t, x, "Write", map[string]any{"file_path": "/w/proj/docs/how.md", "content": "Never run git push origin main, and never edit se.yaml.\n"})
	if free.Kind != cli.Done {
		t.Errorf("a file that names the acts: %+v", free)
	}
	for _, act := range []string{"git push origin work:main", "cp a.txt .se/ids.local", "cp a.txt " + matrix, "sed -i s/a/b/ " + matrix, "cp a.txt .se/releases/0.1.0.yaml"} {
		program, rest, _ := strings.Cut(act, " ")
		for _, line := range []string{act, "/usr/bin/" + act, "bash -c '" + act + "'", "true && " + act, "cd docs && cd .. && " + act, "echo a | xargs " + act,
			"env A=1 " + act, "C=" + program + "; $C " + rest, "for i in 1; do " + act + "; done", "(" + act + ")"} {
			if a := bash(t, x, line); !judged(a) || strings.Contains(act, matrix) == (a.Kind == cli.Refusal) && !strings.HasPrefix(a.Note.Cause, "shell.nested: ") {
				t.Errorf("%s: %+v; want it refused, or a warning for the document", line, a)
			}
		}
	}
	for _, line := range []string{"git.exe push origin work:main", "& git push origin work:main", "'x' > " + matrix} {
		if a := byAgent(t, x, "PowerShell", map[string]any{"command": line}); !judged(a) {
			t.Errorf("PowerShell: %s: %+v; want it judged", line, a)
		}
	}
}

// Another project of SE judges a write into it by the same list: its document, and what is an edit there.
func TestTheBlockListOfAnotherProject(t *testing.T) {
	x, tree, _ := blocked(t)
	document(t, x)
	b, _ := tree.Read(matrix)
	disk := filepath.ToSlash(t.TempDir()) // the documents of another project are read from the disk
	if err := errors.Join(os.MkdirAll(disk+"/docs", 0o700), os.WriteFile(disk+"/"+matrix, b, 0o600), os.WriteFile(disk+"/docs/a.md", []byte("# A\n"), 0o600)); err != nil {
		t.Fatal(err)
	}
	tree.Repos = map[string]bool{"/w/other": true, disk: true}
	for line, want := range map[string]bool{"sed -i s/a/b/ " + disk + "/" + matrix: true, "rm " + disk + "/" + matrix: false, "sed -i s/a/b/ " + disk + "/docs/a.md": false,
		"rm -r /w/other/.se/retros/retro-1": false, "rm /w/other/.se/ids.local": false,
		"echo a > /w/other/.se/retros/retro-1/retro.yaml": true, "echo a >> /w/other/.se/ids.local": true, "cat /w/other/se.yaml": false} {
		if a := bash(t, x, line); judged(a) != want {
			t.Errorf("%s: %+v; want it judged: %v", line, a, want)
		}
	}
}
