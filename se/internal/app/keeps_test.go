package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/itemindex"
	"se/internal/vc"
	"se/std"
)

// otherHand is a tree whose file changes between SE's read and its write: what another program or the person does meanwhile.
type otherHand struct {
	*files.Fake
	path, now string
}

func (o *otherHand) meanwhile(p string) {
	if p == o.path && o.now != "" {
		_ = o.Seed(p, []byte(o.now))
		o.now = ""
	}
}

func (o *otherHand) Write(p string, b []byte, by string) error {
	o.meanwhile(p)
	return o.Fake.Write(p, b, by)
}

func (o *otherHand) Update(p, by string, change func([]byte) ([]byte, error)) error {
	o.meanwhile(p)
	return o.Fake.Update(p, by, change)
}

// writer is one way in which SE reads a file into fields and writes it again.
type writer struct {
	name, path string
	file       string    // with text of a person at every place where one can stand
	old, now   [2]string // the change, and nothing else
	run        func(x sio.IO) error
}

func said(a cli.Answer) error {
	if a.Kind != cli.Done {
		return errors.New(a.Note.Cause + "; " + a.Note.Remedy)
	}
	return nil
}

func patch(p, field string, v any) func(x sio.IO) error {
	return func(x sio.IO) error {
		s := &sedoc.Service{Files: x.Files, Clock: x.Clock, Std: std.FS}
		_, err := s.Patch(&msg.Request{Kind: sedoc.PatchName, Actor: "agent", Args: map[string]any{"path": p,
			"patch": []any{map[string]any{"op": "replace", "path": field, "value": v}}}})
		return err
	}
}

func writers(t *testing.T) []writer {
	pugh, err := sedoc.Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	card, err := sedoc.Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	made := func(tp *sedoc.Template, id string, v any) string {
		b, err := tp.Home(sedoc.Doc{Template: tp.Ref(), ID: id, State: sedoc.Complete, Instance: v})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	title := func(v any) string { return v.(map[string]any)["title"].(string) }

	// a real document of the template, with a person's text before, in and behind the fields
	var ws []writer
	for name, v := range pugh.Valid {
		id := strings.TrimSuffix(name, ".json")
		s := made(pugh, id, v)
		s = strings.Replace(s, "---\nse:\n", "---\n# mine\ntags: [a, b]   # two\n\nse:\n", 1)
		s = strings.Replace(s, "\n---\n\n# "+title(v)+"\n\n", "\nowner: 'me'\n---\n\nWords before the title.\n\n```md\n# "+title(v)+"\n```\n\n# "+title(v)+"\n\nWhy we ask.  \n\n\n- a list\n\n```\n# "+title(v)+"\n```\n\n", 1)
		s = strings.Replace(s, "criteria:\n", "\n# the criteria come from the person\ncriteria:\n", 1)
		s = strings.TrimSuffix(s, "```\n") + "# the end of the block\n```\n\n## What follows\n\n```go\ncode\n```\n\nLast words.\n"
		if strings.Count(s, "mine")+strings.Count(s, "Words before")+strings.Count(s, "the person\ncriteria") != 3 {
			t.Fatalf("the text of the person is not in %s:\n%s", name, s)
		}
		ws = append(ws, writer{name: "se doc patch of " + id, path: "docs/" + id + ".md", file: s,
			old: [2]string{"# " + title(v) + "\n\nWhy", "title: " + title(v) + "\n"}, now: [2]string{"# New\n\nWhy", "title: New\n"},
			run: patch("docs/"+id+".md", "/title", "New")})
	}
	c := card.Valid["package-card.json"]
	id := c.(map[string]any)["id"].(string)
	s := strings.Replace(made(card, id, c), "title: ", "\n# the name says it\ntitle:   ", 1)
	ws = append(ws, writer{name: "se doc patch of a card", path: "cards/" + id + ".md", file: s,
		old: [2]string{fmt.Sprintf("estimate_min: %v\n", c.(map[string]any)["estimate_min"])}, now: [2]string{"estimate_min: 77\n"},
		run: patch("cards/"+id+".md", "/estimate_min", 77)})

	const change = "---\n# from the talk\nformat: change/1\nid: CR-1\nenters: s2\nchanges: [ F1, F2 ]\nstate: open\nmine: 'x'\n---\n\n\n  An idea.\n\nMore.\n\n\n"
	const record = "---\nid: CR-00001\ntemplate: change-request\ntitle: \"An idea\"   # said twice\n\nmine: [a,b]\nstate: open\n---\n\n\nText.\n\n\n"
	const item = "---\nid: F1\n\n# asked for\ntemplate: finding   # its form\nlist: [a,b]\nstate:   'open'\n---\nBody.  \n\n\n\ttabs\n"
	const config = "# mine\nproject: {name: rig}\n\nlearn.x:   3   # three\n\n\n# the end\n"
	const raid = "---\nformat: raid/1\nmine: x\n---\n\nWords.\n\n" + "| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n" +
		"| I1 | issue | one | | | | | me | |\n\nBetween.\n\n## Closed\n\n- I0 closed 2026-12-01 by me: done\n\n## Mine\n\nLast words.\n\n\n"
	const trust = "# mine\nproject: {name: rig}\n\ncomponents:\n  acme:\n    remote:   r   # ours\n    version: v1.0.0\n\n# the end\n"
	one := func(o, n string) (a, b [2]string) { return [2]string{o}, [2]string{n} }
	add := func(name, p, file, old, now string, run func(x sio.IO) error) {
		w := writer{name: name, path: p, file: file, run: run}
		w.old, w.now = one(old, now)
		ws = append(ws, w)
	}
	config1 := func(args ...string) func(x sio.IO) error {
		return func(x sio.IO) error {
			return said(state.Config(x, schema(), args))
		}
	}
	add("se change drop", "docs/changes/CR-1.md", change, "state: open\n", "state: closed\nreason: not needed\n", func(x sio.IO) error {
		return said(state.Change(x, []string{"drop", "CR-1", "--reason", "not needed"}, nil))
	})
	add("a change request closed", "docs/changes/CR-00001.md", record, "state: open\n", "state: closed\nclosed: not needed\n", func(x sio.IO) error {
		_, err := vc.Close(vc.Workspace{Files: x.Files, VCS: x.VCS, By: "work"}, "CR-00001", "not needed")
		return err
	})
	add("items/put", "docs/findings/F1.md", item, "state:   'open'", "state: 'done'", func(x sio.IO) error {
		x.Hub = testHub(t, clock.NewFake(time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)))
		h := busOf(t, x)
		itemindex.Serve(t, h, x.Files, x.VCS)
		p, err := h.Port(learn.ModuleName)
		if err != nil {
			return err
		}
		_, err = p.Call(items.PutName, &msg.Request{Type: "request", V: msg.Version("request"), Kind: items.PutName, Actor: "agent", Args: map[string]any{
			"path": "docs/findings/F1.md", "template": "finding", "fields": map[string]any{"state": "done"}}})
		return err
	})
	add("se config set", "se.yaml", config, "learn.x:   3   # three\n", "learn.x:   3   # three\nrule.chk-035.level: warning\n", config1("set", "rule.chk-035.level", "warning", "--project", "--reason", "r"))
	add("a setting set", "se.yaml", config, "learn.x:   3   # three\n", "learn.x: 4   # three\n", func(x sio.IO) error {
		return x.Files.Update("se.yaml", settings.ModuleName, func(b []byte) ([]byte, error) {
			return settings.SetKey(b, "", "learn.x", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: "4"})
		})
	})
	add("a trust recorded", "se.yaml", trust, "version: v1.0.0\n", "version: v1.0.0\n    trust:\n      version: v1.0.0\n      hash: ab\n", func(x sio.IO) error {
		return x.Files.Update("se.yaml", settings.ModuleName, func(b []byte) ([]byte, error) {
			return sedoc.SetTrust(b, "acme", sedoc.Trust{Version: "v1.0.0", Hash: "ab"})
		})
	})
	add("se raid add", "docs/raid.md", raid, "| me | |\n", "| me | |\n| I2 | issue | two |  |  |  |  | you |  |\n", func(x sio.IO) error {
		return said(learn.Raid(x, []string{"add", "issue", "two", "--source", "you"}, "", checks.RaidGate))
	})
	add("se raid close", "docs/raid.md", raid, "by me: done\n", "by me: done\n- I1 closed 2026-12-23 by person: over\n", func(x sio.IO) error {
		return said(learn.Raid(x, []string{"close", "I1", "--reason", "over"}, "", checks.RaidGate))
	})
	add("se change enter", "docs/changes/CR-1.md", strings.Replace(change, "enters: s2", "enters: 6.1", 1), "mine: 'x'\n", "mine: 'x'\nwhen: now\n", func(x sio.IO) error {
		return said(state.Change(x, []string{"enter", "CR-1", "now"}, nil))
	})
	moved := ws[0]
	old := pugh.Name + "@0.9.0"
	moved.name, moved.old, moved.now = "se new moves "+moved.path, [2]string{"se-std/" + old}, [2]string{pugh.Ref()}
	moved.file = strings.Replace(moved.file, pugh.Ref(), "se-std/"+old, 1)
	moved.run = func(x sio.IO) error {
		s := &sedoc.Service{Files: x.Files, Clock: x.Clock, Std: std.FS}
		_, err := s.Move(&msg.Request{Kind: sedoc.MoveName, Actor: "person", Args: map[string]any{"paths": []string{moved.path}, "write": true}})
		return err
	}
	ws = append(ws, moved)
	return ws
}

// No writer of SE drops what it does not understand: the words, the keys, the comments and the layout of a person stay byte
// for byte, in a file of Windows and in one without an end of line at its end too. And none writes over a second change.
func TestAWriterChangesOnlyItsFields(t *testing.T) {
	for _, w := range writers(t) {
		want := w.file
		for i, o := range w.old {
			if o == "" {
				continue
			}
			if strings.Count(want, o) != 1 {
				t.Fatalf("%s: %q stands %d times in\n%s", w.name, o, strings.Count(want, o), want)
			}
			want = strings.Replace(want, o, w.now[i], 1)
		}
		for _, form := range []struct {
			name string
			of   func(string) string
		}{
			{"LF", func(s string) string { return s }},
			{"CRLF", func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }},
			{"a mark of the byte order", func(s string) string { return "\ufeff" + s }},
			{"no end of line", func(s string) string { return strings.TrimRight(s, "\n") }},
		} {
			t.Run(w.name+", "+form.name, func(t *testing.T) {
				x, tree := writerWorld(t, w, form.of(w.file))
				if err := w.run(x); err != nil {
					t.Fatal(err)
				}
				if b, _ := tree.Read(w.path); string(b) != form.of(want) {
					t.Errorf("the file is\n%s\nwant\n%s", show(string(b)), show(form.of(want)))
				}
			})
		}
		t.Run(w.name+", a second change", func(t *testing.T) {
			x, tree := writerWorld(t, w, w.file)
			second := w.file + "\n# the second hand\n"
			x.Files = &otherHand{Fake: tree, path: w.path, now: second}
			err := w.run(x)
			b, _ := tree.Read(w.path)
			if !strings.Contains(string(b), "# the second hand\n") || err != nil && string(b) != second {
				t.Errorf("%v: the second change is gone:\n%s", err, b)
			}
		})
	}
}

// show gives a text with its line ends and blanks, so that a difference is seen.
func show(s string) string {
	b, _ := json.Marshal(s)
	return strings.ReplaceAll(string(b), `\n`, "\\n\n")
}

// writerWorld is an SE project on a work branch with the file of the writer.
func writerWorld(t *testing.T, w writer, file string) (sio.IO, *files.Fake) {
	t.Helper()
	table := resolve.BuiltinTable()
	owners := files.Owners{files.Root: sedoc.Owner, "docs/findings/": learn.ModuleName}
	for k, v := range table.Owners {
		owners[k] = v
	}
	tree := files.NewFake(files.Rules{Owners: owners, Local: table.Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	for p, s := range map[string]string{"se.yaml": "project: {name: rig}\n", fivesteps.Path: fivesteps.CUE, w.path: file} {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC))}, tree
}
