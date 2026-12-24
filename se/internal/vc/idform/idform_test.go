package idform

import (
	"strings"
	"testing"
)

// U-T8: input is case-insensitive; I and L read as 1, O as 0.
func TestIDInputCaseInsensitive(t *testing.T) {
	for in, want := range map[string]string{"d-x92hb": "D-X92HB", "D-X92HB": "D-X92HB", "req-o1lio": "REQ-01110"} {
		if got := NormalID(in); got != want {
			t.Errorf("NormalID(%q) = %q; want %q", in, got, want)
		}
	}
}

// The id of a page of a docs site is no ID of an item; an id with the form of an ID is, and so is any id of a page that says
// what the item is.
func TestItemIDOfAPage(t *testing.T) {
	for front, want := range map[string]string{
		"id: intro": "", "id: 1_simple_cli\ntitle: A CLI": "", "id: getting-started\nsidebar_position: 2": "", "id: a-guide": "", "id: tab-panes": "", "id: 404": "",
		"id: R1": "R1", "id: REQ-7K3MQ": "REQ-7K3MQ", "id: req-aaaaa": "req-aaaaa", "id: A": "A", "id: F31.a": "F31.a", `id: "UC-2"`: "UC-2",
		"id: Budget\nkind: requirement": "Budget", "id: Story 4\ntraces: []": "Story 4",
		"title: x\n  id: R1": "", "se:\n  template: se-std/pugh@1.0.0\n  id: pump\n  state: draft": "pump", "se:\n  id: intro\nauthor:\n  state: Ohio": "",
	} {
		page := "---\n" + front + "\n---\n# T\n"
		for _, b := range []string{page, strings.ReplaceAll(page, "\n", "\r\n")} {
			if got := ItemID([]byte(b)); got != want {
				t.Errorf("%q: %q; want %q", b, got, want)
			}
		}
		if got := ItemID([]byte(strings.ReplaceAll("---\n"+front+"\n---\n# T\n", "\n", "\r\n"))); got != want {
			t.Errorf("with the line ends of Windows: %q: %q; want %q", front, got, want)
		}
	}
}

// A checkout on Windows can have each line end as CR LF: an item stays an item.
func TestAnItemWithWindowsLineEnds(t *testing.T) {
	page := "---\nid: R1\nkind: requirement\n---\n# T\n"
	if got := ItemID([]byte(strings.ReplaceAll(page, "\n", "\r\n"))); got != "R1" {
		t.Errorf("the ID is %q; want R1", got)
	}
}
