package step

import (
	"strings"
	"testing"

	"se/internal/keep"
	"se/internal/state"
	"se/internal/testkit/wild"
	wstate "se/internal/work/state"
)

// Any page as the list of the documents: every line of the person stays, and the second step changes nothing.
func TestAnyListKeepsItsText(t *testing.T) {
	m := wild.New(4)
	x, tree, _ := project(t, "work")
	for _, p := range []string{"docs/need.md", "docs/other.md"} {
		_ = tree.Seed(p, []byte("x"))
	}
	step := state.Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
	own := []string{"- [[need|My @]]\n", "- [[need]] @\n", "- [[@#a]] words\n", "- ```\n  - [[gone|x]]\n  ```\n", "```\n- [[need|Need and checks]]\n```\n", "  - [[other|@]]\n"}
	for i := range 1500 {
		m.Begin()
		text := ""
		if m.IntN(2) == 0 {
			text = "---\n" + m.YAML() + "title: x\n---\n"
		}
		text = m.Form(text + m.Markdown(own...) + m.Markdown(own...))
		_ = tree.Seed(manifestPath, []byte(text))
		var runs []string
		for range 2 {
			if _, err := list(x, []state.Step{step}, step, nil); err != nil {
				t.Fatal(err)
			}
			b, _ := tree.Read(manifestPath)
			runs = append(runs, string(b))
		}
		if l, lost := wild.Lost(m.Said, runs[0]); lost {
			t.Fatalf("page %d\n%s\nbecomes\n%s\nwithout %q", i, text, runs[0], l)
		}
		if runs[0] != runs[1] || wild.Mixed(runs[0]) || !strings.Contains(runs[0], "[[need") || !strings.Contains(runs[0], "[[other") {
			t.Fatalf("page %d\n%s\nbecomes\n%s\nand then\n%s", i, text, runs[0], runs[1])
		}
	}
}

// Any front matter is read to its end, and a change request that is closed keeps the rest of it.
func TestAnyFrontMatterIsRead(t *testing.T) {
	m := wild.New(5)
	for i := range 2500 {
		m.Begin()
		head, broken := m.YAML()+"state: open\n"+m.YAML(), m.IntN(5) == 0
		if broken {
			head += m.Broken()
		}
		said := m.Said
		k, _ := wstate.FrontMatter([]byte(m.Form("---\n" + head + "---\n" + m.Markdown())))
		if !broken && k["state"] != "open" {
			t.Fatalf("text %d: the state is %q\n%s", i, k["state"], head)
		}
		now, err := keep.Set([]byte(head), [2]string{"state", "closed"}, [2]string{"reason", "a: # b"})
		if err != nil {
			if !broken {
				t.Fatalf("text %d: %v\n%s", i, err, head)
			}
			continue
		}
		k, _ = wstate.FrontMatter([]byte("---\n" + string(now) + "---\n"))
		if l, lost := wild.Lost(said, string(now)); lost || k["state"] != "closed" || k["reason"] != "a: # b" {
			t.Fatalf("text %d\n%s\nbecomes\n%s\nwithout %q", i, head, now, l)
		}
	}
}
