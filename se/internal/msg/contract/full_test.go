package contract

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"

	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/golden"
)

// The module root se/, from se/internal/msg/contract.
var root = os.DirFS("../../..")

// replies gives the reply of every error case of the contracts, as the sorted lines of its CUE text, keyed
// "<name> / <case>".
func replies(t *testing.T, c *Checker) map[string]string {
	t.Helper()
	out := map[string]string{}
	it, err := c.root.LookupPath(cue.ParsePath("#requests")).Fields(cue.Definitions(true))
	if err != nil {
		t.Fatal(err)
	}
	for it.Next() {
		name := it.Selector().Unquoted()
		er, err := it.Value().LookupPath(cue.ParsePath("errors")).Fields()
		if err != nil {
			continue
		}
		for er.Next() {
			// the lines sorted: the order of the fields is no part of the reply
			lines := strings.Split(fmt.Sprint(er.Value().LookupPath(cue.ParsePath("reply"))), "\n")
			sort.Strings(lines)
			out[name+" / "+er.Selector().Unquoted()] = strings.Join(lines, "\n")
		}
	}
	return out
}

// T1 of MOD1.4 (the card): every error case gives the same refusal or answer as before the move. The golden file
// was first written from the one contracts.cue before the move. The seeded bad messages are K-1,
// TestSameRefusalAsToday.
func TestSameRefusals(t *testing.T) {
	c, err := Full(root)
	if err != nil {
		t.Fatal(err)
	}
	got := replies(t, c)
	if golden.Renew() {
		out, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile("testdata/replies.json", append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile("testdata/replies.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != 25 {
		t.Fatalf("%d error cases in the golden file; want the 25 of the contracts", len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s; remedy: %s\n got  %s\n want %s", k, golden.Remedy(t), got[k], w)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s: a new error case; remedy: %s", k, golden.Remedy(t))
		}
	}
}

// T3 of MOD1.4: each name of the catalog has an example in some examples.cue; each example names a name of the
// catalog; a family's example names a member of the family, which a module writes.
func TestEveryNameHasItsExamples(t *testing.T) {
	cat, err := New()
	if err != nil {
		t.Fatal(err)
	}
	full, err := Full(root)
	if err != nil {
		t.Fatal(err)
	}
	names, err := cat.Names()
	if err != nil {
		t.Fatal(err)
	}
	plan, errs := resolve.BuiltinPlan(names)
	if len(errs) > 0 {
		t.Fatal(&resolve.Refused{Errors: errs})
	}
	b, err := full.Export()
	if err != nil {
		t.Fatal(err)
	}
	type contract struct {
		Examples map[string]struct {
			Member string `json:"member"`
		} `json:"examples"`
	}
	var whole struct{ Values, Requests map[string]contract }
	if err := json.Unmarshal(b, &whole); err != nil {
		t.Fatal(err)
	}
	doc := map[string]map[string]contract{"values": whole.Values, "requests": whole.Requests}
	seen := map[string]bool{}
	for _, part := range []string{"values", "requests"} {
		for n, c := range doc[part] {
			seen[n] = true
			if _, ok := names[n]; !ok {
				t.Errorf("%s: examples of no name of the catalog", n)
			}
			if len(c.Examples) == 0 {
				t.Errorf("%s: no example", n)
			}
			for k, e := range c.Examples {
				if msg.IsFamily(n) != (e.Member != "") || (e.Member != "" && msg.Family(e.Member) != n) {
					t.Errorf("%s, example %q: the member %q", n, k, e.Member)
				}
				if _, ok := plan.Wiring.Lead(e.Member); e.Member != "" && !ok {
					t.Errorf("%s, example %q: no module writes the member %q", n, k, e.Member)
				}
			}
		}
	}
	var missing []string
	for n := range names {
		if !seen[n] {
			missing = append(missing, n)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("names with no examples: %s", strings.Join(missing, ", "))
	}
	if got := ExampleFiles(root); len(got) != 18 {
		t.Errorf("%d examples files, want 18 (the shape, the 15 modules that answer or write a name, the hub of HUB1.9 and sedoc of SET1.1): %v", len(got), got)
	}
}
