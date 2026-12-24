package app

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/state"
)

func TestZZLayout(t *testing.T) {
	x, write := threePassed(t)
	x.Env["SE_CHAT"] = "c1"
	write("se.yaml", "project: {}\ncomponents: {se: {config: {process: {process.with-person: 0}}}}\n")
	model, _ := state.Model(x.Files, x.VCS)
	gate := map[string]state.Step{}
	for _, s := range model {
		gate[s.ID] = s
	}
	base := []struct{ step, p, text string }{
		{"3.1", "ch3/notes/n.md", "We must keep each photo.\n"},
		{"3.2", "ch3/reqs/r.md", "# Requirements\n\n## Must\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n\n## Will not\n\n- F3: It prints.\n"},
		{"6.3", "ch6/contracts/c.yaml", "photo:\n  max: 5\n  door:\n    locked: true\nopen: false\n"},
		{"6.3", "ch6/contracts/c.go", "package c\n\nfunc f() {\n\t// lock the door\n\tlock()\n}\n"},
		{"6.3", "ch6/contracts/c.py", "def f(x):\n    if x:\n        lock()\n    send()\n"},
		{"6.3", "ch6/contracts/c.md", "- The door is locked\n\n  - but not in a fire\n- Alarm: on\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\nSee [it](a.md) ![p](a.png)\n<!-- se: keep -->\n\nname: `a  b`\n"},
		{"6.3", "ch6/contracts/Makefile", "a:\n\techo x\n"},
		{"6.3", "ch6/contracts/p.png", "\x89PNG 1 2 3"},
		{"5.4", "ch5/dec/d.md", "# Decisions\n\n- D1: One hub for all.\n- D2: Files stay local (serves F1).\n"},
		{"5.6", "ch5/fit/f.md", "| n | s |\n|---|---|\n| start | 2 |\n| stop | 5 |\n"},
	}
	for _, b := range base {
		write(b.p, b.text)
	}
	for _, s := range []string{"3.1", "3.2"} {
		ends(t, x, "", s, "committed")
	}
	out := ""
	rep := func(c, prep string) {
		write("ch"+c+"/gate-prep/p.md", "The chapter is handed over again, "+fmt.Sprint(len(out))+".\n")
		if st, _ := state.ReadStatus(x); len(st.Changed[prep]) == 0 {
			b, _ := x.Files.Read("ch" + c + "/gate-prep/p.md")
			was, _ := x.VCS.Show("HEAD", "ch"+c+"/gate-prep/p.md")
			t.Fatalf("%q %q %v", b, was, st.Changed)
		}
		ends(t, x, "", prep, "committed")
		r, _, _ := reviewOf(x, gate["gate-"+c])
		write("ch"+c+"/gate/r.md", "The review.\n\n## "+r.Part()+"\n\nNo finding on it.\n\n## Open points\n\nnone\n\nVerdict: passed, by the second reviewer\n")
		code, o, e := run(x, "", "gate-"+c)
		if code != 0 {
			t.Fatal(o, e)
		}
		if !strings.Contains(o, "ready for the person") {
			st, _ := state.ReadStatus(x)
			t.Fatalf("%s %s %+v", o, e, st)
		}
		blesses(t, x, "gate-"+c)
	}
	rep("3", "3.5")
	ends(t, x, "", "5.4", "committed")
	ends(t, x, "", "5.6", "committed")
	rep("5", "5.7")
	ends(t, x, "", "6.3", "committed")
	rep("6", "6.9")
	for _, c := range []struct{ name, gate, path, old, new string }{
		{"number in a table", "gate-5", "ch5/fit/f.md", "| start | 2 |", "| start | 9 |"},
		{"moved rows", "gate-5", "ch5/fit/f.md", "| start | 2 |\n| stop | 5 |", "| stop | 5 |\n| start | 2 |"},
		{"not in a contract", "gate-6", "ch6/contracts/c.md", "is locked", "is not locked"},
		{"changed link", "gate-6", "ch6/contracts/c.md", "(a.md)", "(b.md)"},
		{"changed picture link", "gate-6", "ch6/contracts/c.md", "(a.png)", "(b.png)"},
		{"changed picture bytes", "gate-6", "ch6/contracts/p.png", "3", "4"},
		{"changed ID", "gate-3", "ch3/reqs/r.md", "F2:", "F9:"},
		{"comment for a program", "gate-6", "ch6/contracts/c.md", "se: keep", "se: drop"},
		{"item moved from Must to Will not", "gate-3", "ch3/reqs/r.md", "- F2: It opens the exit.\n\n## Will not\n\n", "\n## Will not\n\n- F2: It opens the exit.\n"},
		{"case of a word", "gate-6", "ch6/contracts/c.yaml", "true", "TRUE"},
		{"file gone", "gate-6", "ch6/contracts/c.yaml", "*", ""},
		{"new file", "gate-6", "ch6/contracts/new.yaml", "", "a: 1\n"},
		{"new empty file", "gate-6", "ch6/contracts/on.flag", "", " \n"},
		{"YAML: key out of its map (indent)", "gate-6", "ch6/contracts/c.yaml", "\nopen: false", "\n    open: false"},
		{"YAML: max moves under door (indent)", "gate-6", "ch6/contracts/c.yaml", "    locked: true", "  locked: true"},
		{"Python: send() only if x (indent)", "gate-6", "ch6/contracts/c.py", "    send()", "        send()"},
		{"Go: the call goes into the comment (line end)", "gate-6", "ch6/contracts/c.go", "door\n\tlock()", "door lock()"},
		{"Markdown: Alarm goes into code (indent)", "gate-6", "ch6/contracts/c.md", "- Alarm: on", "\n        - Alarm: on"},
		{"Markdown: spaces in a code span", "gate-6", "ch6/contracts/c.md", "`a  b`", "`a b`"},
		{"Makefile: tab to spaces", "gate-6", "ch6/contracts/Makefile", "\techo", "    echo"},
		{"text with no item: must -> must not", "gate-3", "ch3/notes/n.md", "must keep", "must not keep"},
		{"text with no item: gone whole", "gate-3", "ch3/notes/n.md", "*", ""},
	} {
		was, no := x.Files.Read(c.path)
		now := c.new
		if c.old != "*" && no == nil {
			if !strings.Contains(string(was), c.old) {
				t.Fatal(c.name)
			}
			now = strings.Replace(string(was), c.old, c.new, 1)
		}
		if c.old == "*" {
			x.Files.(*files.Fake).Delete(c.path)
		} else {
			write(c.path, now)
		}
		r, ok, err := reviewOf(x, gate[c.gate])
		out += fmt.Sprintf("%-46s %-5s %s %v %v\n", c.name, r.Size, r.Why, ok, err)
		if no != nil {
			x.Files.(*files.Fake).Delete(c.path)
		} else {
			write(c.path, string(was))
		}
	}
	// the forecast of se change and the review of the gate, for one change of F1, on which D2 rests
	write("ch3/reqs/r.md", strings.Replace(base[1].text, "counts the photos", "counts no photos", 1))
	code, o, e := run(x, "", "change", "add", "count none", "--changes", "F1")
	out += fmt.Sprint(code, o, e)
	_, o, e = run(x, "", "change", "gates", "CR-1")
	out += "FORECAST: " + o + e
	_, o, e = run(x, "", "change", "suspects", "CR-1")
	out += "SUSPECTS: " + o + e
	for _, g := range []string{"gate-3", "gate-5", "gate-6"} {
		r, _, _ := reviewOf(x, gate[g])
		out += "REVIEW " + g + ": " + r.Says() + "\n"
	}
	// play it to the end
	for _, s := range []string{"3.2"} {
		ends(t, x, "", s, "committed")
	}
	rep("3", "3.5")
	for _, s := range []string{"5.4", "5.6"} {
		_, o, e = run(x, "", s)
		out += s + ": " + o + e
		_, o, e = run(x, "", "step", "done", s, "--reason", "it holds")
		out += s + ": " + o + e
	}
	write("ch5/gate-prep/p.md", "The chapter is handed over a third time.\n")
	_, o, e = run(x, "", "5.7")
	out += "5.7: " + o + e
	st, _ := state.ReadStatus(x)
	out += "gate-5 is " + fmt.Sprint(st.Gate["gate-5"], " blessed ", st.Blessed["gate-5"]) + "\n"
	t.Fatal("\n" + out)
}
