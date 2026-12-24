package sedoc

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/keep"
	"se/internal/testkit/wild"
	"se/std"
)

// Any document that a person wrote in: a change is written so that it is read back, the second write changes nothing, and no line of the
// person is gone or stands elsewhere. Else it is refused, with the lines.
func TestAnyDocumentKeepsItsText(t *testing.T) {
	m := wild.New(1)
	pugh, err := Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	var insts []any
	for _, v := range pugh.Valid {
		insts = append(insts, v)
	}
	refused := map[string]int{}
	const runs = 2500
	for i := range runs {
		m.Begin()
		broken := m.IntN(20) == 0
		was := Doc{Template: pugh.Ref(), ID: "D1", State: Complete, Instance: insts[0]}
		title := heading(was.Instance)
		b, err := pugh.Home(was)
		if err != nil {
			t.Fatal(err)
		}
		_, data, _ := strings.Cut(string(b), "```se:pugh\n")
		front := fmt.Sprintf("se:\n  template: %s\n  id: D1\n  state: complete\n", was.Template)
		own := []string{title + "\n", "```se:pugh\ntitle: @\n```\n", "````\n```se:pugh\ntitle: @\n```\n````\n", "```md\n" + title + "\n```\n"}
		if m.IntN(3) > 0 {
			own = own[3:]
		}
		text := "---\n" + m.YAML()
		if broken {
			text += m.Broken()
		}
		text += front + m.YAML() + "---\n" + m.Markdown(own...) + title + "\n" + m.Markdown(own...) + "```se:pugh\n"
		for j, l := range strings.SplitAfter(strings.TrimSuffix(data, "```\n"), "\n") {
			if l != "" && l[0] != ' ' && l[0] != '-' && j > 0 && m.IntN(3) == 0 {
				text += m.Say("# note " + m.Name() + "\n")
			}
			text += l
		}
		text = m.Form(text + "```\n" + m.Markdown(own...))
		if was, err = ReadHome([]byte(text)); err != nil {
			if !broken {
				t.Fatalf("text %d is not read: %v\n%s", i, err, text)
			}
			continue
		}
		now := was
		now.State = Draft
		if inst, ok := copied(was.Instance).(map[string]any); ok && m.IntN(4) > 0 {
			inst["title"] = "New " + m.Name()
			now.Instance = inst
		}
		overKeeps(t, i, pugh, m, text, was, now, refused)
	}
	if n := refused["any"]; n > runs/4 {
		t.Errorf("%d of %d are refused", n, runs)
	}
	t.Log(refused)
}

func overKeeps(t *testing.T, i int, tp *Template, m *wild.Maker, text string, was, now Doc, refused map[string]int) {
	t.Helper()
	got, err := tp.Over([]byte(text), was, now)
	if err != nil {
		if l := (keep.Lost{}); errors.As(err, &l) {
			refused["any"]++
			refused[l.Cause]++
		} else {
			t.Fatalf("text %d: %v\n%s", i, err, text)
		}
		return
	}
	d, err := ReadHome(got)
	if err != nil || text1(d.Instance) != text1(now.Instance) || d.State != now.State {
		t.Fatalf("text %d\n%s\nbecomes\n%s\nand is not read back: %v", i, text, got, err)
	}
	if l, lost := wild.Lost(m.Said, string(got)); lost {
		t.Fatalf("text %d\n%s\nbecomes\n%s\nwithout %q", i, text, got, l)
	}
	if wild.Mixed(string(got)) && !wild.Mixed(text) {
		t.Fatalf("text %d\n%q\nhas line ends of both kinds", i, got)
	}
	if twice, err := tp.Over(got, d, now); err != nil || string(twice) != string(got) {
		t.Fatalf("text %d: the second write gives %v\n%s", i, err, twice)
	}
}

// text1 gives an instance by its fields and the text of its body: a heading in a new lead is read as a part.
func text1(inst any) string {
	m, ok := copied(inst).(map[string]any)
	if body, has := m[BodyField].(map[string]any); ok && has {
		s, _ := renderParts(body, 2)
		if m[BodyField] = sections(s); s == "" {
			delete(m, BodyField)
		}
	}
	return Hash(m)
}

func copied(v any) any {
	c, _ := decode(mustJSON(v))
	return c
}

// The same for a document whose fields are its front matter and whose parts are its Markdown.
func TestAnyItemKeepsItsText(t *testing.T) {
	m := wild.New(2)
	tp, err := Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	refused := map[string]int{}
	const runs = 2500
	for i := range runs {
		m.Begin()
		text := "---\n" + m.YAML() + "template: " + tp.Ref() + "\nid: A1\n" + m.YAML()
		broken := m.IntN(20) == 0
		if broken {
			text += m.Broken()
		}
		text = m.Form(text + "---\n" + m.Markdown() + m.Markdown() + m.Markdown())
		was, err := ReadHome([]byte(text))
		if err != nil {
			if !broken {
				t.Fatalf("text %d is not read: %v\n%s", i, err, text)
			}
			continue
		}
		now := was
		inst := copied(was.Instance).(map[string]any)
		now.Instance = inst
		inst["title"] = "New " + m.Name()
		if body, ok := inst[BodyField].(map[string]any); ok {
			for { // a part anywhere gets a new lead
				secs, _ := body["sections"].(map[string]any)
				outline, _ := body["outline"].(string)
				names := strings.Split(outline, "\n")
				if len(secs) == 0 || m.IntN(4) == 0 {
					break
				}
				body = secs[names[m.IntN(len(names))]].(map[string]any)
			}
			if m.IntN(2) == 0 {
				gone := strings.Split(body["lead"].(string), "\n")
				said := m.Said
				m.Begin()
				lead := trimmed(m.Markdown())
				m.Said = nil
				for _, s := range said {
					if len(gone) > 0 && strings.TrimSpace(s) == strings.TrimSpace(gone[0]) {
						gone = gone[1:]
					} else if strings.TrimSpace(s) != "" && strings.Contains(s, "w") {
						m.Said = append(m.Said, s)
					}
				}
				body["lead"] = lead
			}
		}
		overKeeps(t, i, tp, m, text, was, now, refused)
	}
	if n := refused["any"]; n > runs/4 {
		t.Errorf("%d of %d are refused", n, runs)
	}
	t.Log(refused)
}

// A list where the template wants one value is an error with its place, and no crash: CUE gives a list of a conflict its places as fields.
//
// serves: F44.a
func TestAListWhereOneValueBelongsIsAnError(t *testing.T) {
	pugh, err := Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	for want, candidate := range map[string]any{
		"/candidates/0": "x", // what the datum may be comes from the candidates, so theirs comes first
		"/datum":        map[string]any{"key": "today", "label": "Today", "what": "The light of today"},
	} {
		for _, state := range []string{Draft, Complete} {
			es := pugh.Check(map[string]any{"title": "T", "candidates": []any{candidate}, "datum": []any{"x"},
				"criteria": []any{map[string]any{"key": "a", "label": "A", "weight": 5.0}}}, state)
			if !slices.ContainsFunc(es, func(e Error) bool { return e.Path == want }) {
				t.Errorf("%s, %s: %+v", want, state, es)
			}
		}
	}
}
