package vc

import (
	"strings"
	"testing"
)

// F53.a: the mark stands in the front matter of an item, with the reason of the person.
func TestTheMarkIsRead(t *testing.T) {
	for _, c := range []struct {
		name, head, reason string
		in                 bool
	}{
		{"no mark", "id: F12\n", "", false},
		{"a mark", "id: F12\nstate: backlogged\nreason: not for the first customer\n", "not for the first customer", true},
		{"a reason in quotes", "id: F12\nstate: backlogged\nreason: 'no: \"money\" # yet'\n", `no: "money" # yet`, true},
		{"no reason", "id: F12\nstate: backlogged\n", "", true},
		{"another state", "id: F12\nstate: open\nreason: later\n", "", false},
		{"a page with no ID is no item", "state: backlogged\n", "", false},
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			b := strings.ReplaceAll("---\n"+c.head+"---\n\nThe lamp dims.\nstate: of the lamp\n", "\n", eol)
			if reason, in := Backlog([]byte(b)); reason != c.reason || in != c.in {
				t.Errorf("%s: %q %v; want %q %v", c.name, reason, in, c.reason, c.in)
			}
		}
	}
}
