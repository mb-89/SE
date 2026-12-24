package items

import (
	"strings"
	"testing"

	"se/internal/items/itemkit"
	"se/internal/msg"
	"se/internal/testkit/wild"
)

// Any item: a put is read back, the second put changes nothing, no line of the person is gone, and every reader comes to the end.
func TestAnyItemKeepsItsText(t *testing.T) {
	m := wild.New(6)
	for i := range 2500 {
		m.Begin()
		text, broken := m.Markdown("F1: @\n", "| ID | text |\n|---|---|\n| F1 | @ |\n"), false
		broken = strings.HasPrefix(text, "---") // a line --- at the top begins a front matter
		if m.IntN(4) > 0 {
			said := m.Said
			m.Begin()
			head := m.YAML()
			if broken = m.IntN(5) == 0; broken {
				head += m.Broken()
			}
			if m.IntN(2) == 0 {
				head += "id: F1\nstate: open\n"
			}
			text = "---\n" + head + m.YAML() + "---\n" + text
			m.Said = append(m.Said, said...)
		}
		text = m.Form(text)
		put := func(old []byte) ([]byte, error) {
			return merge("docs/F1.md", old, "", "finding", map[string]any{"state": "done: # now", "list": []any{"a", "b # c"}}, "", false)
		}
		_, _ = itemkit.Parse("docs/F1.md", []byte(text)), itemkit.Definitions("docs/F1.md", []byte(text))
		got, err := put([]byte(text))
		if err != nil {
			if r, ok := err.(*msg.Refusal); !broken || !ok {
				t.Fatalf("text %d: %v %v\n%s", i, r, err, text)
			}
			continue
		}
		e := itemkit.Parse("docs/F1.md", got)
		if l, _ := e.Fields["list"].([]any); e.Fields["state"] != "done: # now" || len(l) != 2 || l[1] != "b # c" {
			t.Fatalf("text %d\n%s\nbecomes\n%s\nand is read as %v", i, text, got, e.Fields)
		}
		if l, lost := wild.Lost(m.Said, string(got)); lost {
			t.Fatalf("text %d\n%s\nbecomes\n%s\nwithout %q", i, text, got, l)
		}
		if two, err := put(got); err != nil || string(two) != string(got) || wild.Mixed(string(got)) {
			t.Fatalf("text %d: the second put gives %v\n%s\nfrom\n%s", i, err, two, got)
		}
		if n := strings.Count(string(got), "\ufeff"); n != strings.Count(text, "\ufeff") {
			t.Fatalf("text %d: %d marks of the byte order\n%s", i, n, got)
		}
	}
}
