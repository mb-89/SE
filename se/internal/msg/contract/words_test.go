package contract

import (
	"encoding/json"
	"testing"

	"cuelang.org/go/cue"

	"se/internal/msg/wiring"
)

// elsewhere are the words of a contract that the hub does not read, with their reason. Any other word that a contract says has to reach the hub.
var elsewhere = map[string]string{
	"act": "the checks of a message read it", "assume": "the checks of a message read it", "guarantee": "the checks of a message read it",
	"invariant": "the checks of a message read it",
	"commands":  "a story list, for the tests", "actions": "a story list, for the tests", "examples": "for the tests", "errors": "for the tests",
}

// unread are the words of the lists that Names leaves out, with their reason. The hub does nothing with them.
var unread = map[string]string{
	"does": "text for people", "holds": "text for people", "reserved": "the tests and the page of the contracts read it (tests/contracts); SE has its reserved acts from the module.yaml files",
	"many": "for people: no program reads it", "key": "for people: no program reads it", "default": "Defaults reads it",
}

// words gives the words that v says, with what they say as JSON; "" for a word that is no plain value.
func words(t *testing.T, v cue.Value) map[string]string {
	t.Helper()
	out := map[string]string{}
	it, err := v.Fields()
	if err != nil {
		t.Fatal(err)
	}
	for it.Next() {
		b, _ := it.Value().MarshalJSON()
		out[it.Selector().Unquoted()] = string(b)
	}
	return out
}

// MOD1.4: the hub reads the lists values and requests, and each list copies its contracts word by word. A word that a list leaves out
// has no effect, and nothing says so: each: true of tool/run was lost like that.
func TestEveryWordOfAContractReachesTheHub(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	names, err := c.Names()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []struct{ contracts, shape, list string }{{"#requests", "#RequestContract", "requests"}, {"#values", "#ValueContract", "values"}} {
		said := map[string]bool{}
		it, err := c.root.LookupPath(cue.ParsePath(k.contracts)).Fields()
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for ; it.Next(); n++ {
			name := it.Selector().Unquoted()
			list := words(t, c.root.LookupPath(cue.MakePath(cue.Str(k.list), cue.Str(name))))
			for w, what := range words(t, it.Value()) {
				said[w] = true
				if got, ok := list[w]; elsewhere[w] == "" && (!ok || got != what) {
					t.Errorf("%s says %s: %s, and the list %s says %q; remedy: add the word to the list in contracts.cue", name, w, what, k.list, got)
				}
			}
			for w := range list {
				if _, ok := read[w]; !ok && unread[w] == "" {
					t.Errorf("the list %s has the word %s, and Names does not read it", k.list, w)
				} else if ok && read[w](names[name]) != list[w] {
					t.Errorf("%s: Names reads %s as %s, and the list says %s", name, w, read[w](names[name]), list[w])
				}
			}
		}
		if n == 0 {
			t.Fatalf("no contract in %s: this test looks at nothing", k.contracts)
		}
		shape, err := c.root.LookupPath(cue.ParsePath(k.shape)).Fields(cue.Optional(true))
		if err != nil {
			t.Fatal(err)
		}
		for shape.Next() {
			if w := shape.Selector().Unquoted(); !said[w] && elsewhere[w] == "" {
				t.Errorf("%s may say %s, and no contract does, so nothing shows that it reaches the hub; remedy: take the word out until one needs it", k.shape, w)
			}
		}
	}
}

// read gives what Names read for each word that it reads, as the JSON of the list.
var read = map[string]func(wiring.Name) string{
	"asks":    func(n wiring.Name) string { return text(n.Type) },
	"type":    func(n wiring.Name) string { return text(n.Type) },
	"answers": func(n wiring.Name) string { return text(n.Answers) },
	"wait":    func(n wiring.Name) string { return text(int(n.Wait.Seconds())) },
	"stuck":   func(n wiring.Name) string { return text(int(n.Stuck.Seconds())) },
	"each":    func(n wiring.Name) string { return text(n.Each) },
	"group":   func(n wiring.Name) string { return text(n.Group) },
	"count":   func(n wiring.Name) string { return text(n.Count) },
	"event":   func(n wiring.Name) string { return text(n.Event) },
}

func text(v any) string { b, _ := json.Marshal(v); return string(b) }
