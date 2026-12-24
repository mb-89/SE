package contract_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/msg/contract"
	"se/internal/msg/kit"
	"se/internal/msg/wiring"
	"se/internal/resolve"
	"se/internal/testkit/cost"
)

// checker compiles the contracts once per test.
func checker(t *testing.T) *contract.Checker {
	t.Helper()
	c, err := contract.New()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func refusalOf(t *testing.T, err error) *msg.Refusal {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Fatalf("want a *msg.Refusal, got %v", err)
	}
	return r
}

// K-1 (the card): each seeded bad message gives the refusal of the golden table. The table was written from
// check.go before it went (MSG1.4 C9); a row whose refusal CUE words or decides otherwise says why in "changed".
func TestSameRefusalAsToday(t *testing.T) {
	c := checker(t)
	b, err := os.ReadFile("testdata/refusals.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Case    string          `json:"case"`
		Message json.RawMessage `json:"message"`
		Refusal *msg.Refusal    `json:"refusal"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	refused := 0
	for _, r := range rows {
		err := c.Check(r.Message)
		if r.Refusal == nil {
			if err != nil {
				t.Errorf("%s: want no refusal, got %v", r.Case, err)
			}
			continue
		}
		refused++
		got := refusalOf(t, err)
		if !slices.Contains([]errid.ID{errid.MsgRuleText, errid.MsgRuleEnum, errid.MsgRuleEntry, errid.MsgRuleGiven, errid.MsgRuleBound, errid.MsgRuleMissing, errid.MsgRuleKind, errid.MsgRuleField, errid.MsgRuleAbsent}, got.ID) {
			t.Errorf("%s: the refusal has no rule ID (DEC-U81): %q", r.Case, got.ID)
		}
		got.ID = nil
		if !reflect.DeepEqual(got, r.Refusal) {
			t.Errorf("%s:\n got  %+v\n want %+v", r.Case, got, r.Refusal)
		}
	}
	if refused < 150 {
		t.Errorf("only %d seeded bad messages; the table lost rows", refused)
	}
}

// K-2: every recorded fixture of the kit passes; a verdict that allows needs no cause.
func TestGoodMessagesPass(t *testing.T) {
	c := checker(t)
	n := 0
	for _, f := range kit.Fixtures() {
		for _, m := range kit.Load(t, f) {
			b, err := msg.Encode(m)
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			if err := c.Check(b); err != nil {
				t.Errorf("%s: %v", f, err)
			}
			n++
		}
	}
	if n == 0 {
		t.Fatal("no fixtures")
	}
	if err := c.Check([]byte(`{"type":"verdict","v":1,"allow":true,"cause":"","expectation":"","remedy":"","reason":""}`)); err != nil {
		t.Errorf("an allowing verdict: %v", err)
	}
}

// K-3: a field the type lacks is refused with its name.
func TestUnknownFieldRefused(t *testing.T) {
	c := checker(t)
	r := refusalOf(t, c.Check([]byte(`{"type":"note","v":1,"id":"n1","session":"s1","colour":"red"}`)))
	if r.ID != errid.MsgRuleField || !strings.Contains(r.Cause, `"colour"`) {
		t.Errorf("%+v", r)
	}
	r = refusalOf(t, c.Check([]byte(`{"type":"mood","v":1}`)))
	if r.ID != errid.MsgContractFrame {
		t.Errorf("an unknown type: %+v", r)
	}
}

// K-4 (C12): one check costs at most its budget in instructions; the compile is counted apart.
func TestCheckCost(t *testing.T) {
	c := checker(t)
	good := []byte(`{"type":"finding","v":1,"id":"f1","rule":"r","severity":"error","cause":"c","expectation":"e",` +
		`"remedy":"r","link":"l"}`)
	cost.AtMost(t, "one check of a good finding", time.Millisecond, func() {
		if err := c.Check(good); err != nil {
			t.Error(err)
		}
	})
	cost.AtMost(t, "one compile of the contracts", 100*time.Millisecond, func() {
		if _, err := contract.New(); err != nil {
			t.Error(err)
		}
	})
}

// The set of the findings names the field that groups its members and the field that is counted; both are text fields
// of its type. The session events and the changed items are news
// each time.
func TestNamesGiveGroupsAndEvents(t *testing.T) {
	names, err := checker(t).Names()
	if err != nil {
		t.Fatal(err)
	}
	f := &msg.Finding{Path: "docs/a.md", Severity: "error"}
	n := names["findings/*"]
	if msg.Field(f, n.Group) != "docs/a.md" || msg.Field(f, n.Count) != "error" {
		t.Errorf("findings/*: group %q, count %q; want path and severity", n.Group, n.Count)
	}
	if !names["session/events"].Event || !names["items/changed"].Event || n.Event {
		t.Error("session/events and items/changed are values of events, findings/* is not")
	}
}

// K-7: the names, kinds, types and defaults read from the compiled CUE are those of the contracts.json that SE
// read before (golden table written from it before it went). MOD1.4: the four findings names are the family
// findings/*, with their kind, type and default.
func TestNamesFromCUE(t *testing.T) {
	c := checker(t)
	b, err := os.ReadFile("testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]struct {
		Kind, Type, Answers string
		Default             json.RawMessage
	}
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	names, err := c.Names()
	if err != nil {
		t.Fatal(err)
	}
	defaults := c.Defaults()
	if len(names) != len(want) {
		t.Errorf("%d names, want %d", len(names), len(want))
	}
	for n, w := range want {
		got := names[n]
		if got.Kind != w.Kind || got.Type != w.Type || got.Answers != w.Answers {
			t.Errorf("%s: %+v, want %+v", n, got, w)
		}
		if !jsonEqual(defaults[n], w.Default) {
			t.Errorf("%s: default %s, want %s", n, defaults[n], w.Default)
		}
	}
}

func jsonEqual(a, b json.RawMessage) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

// A broken copy of the contracts gives an error with its ID, not a panic.
func TestBrokenContractsRefused(t *testing.T) {
	_, err := contract.Compile("package msg\n#types: {")
	if r := refusalOf(t, err); r.ID != errid.MsgContractCompile {
		t.Errorf("%+v", r)
	}
}

// W1 of MSG1.3, moved here: the real wiring, the plan of the built-in modules, loads with the names of the
// compiled contracts.
func TestRealWiringLoads(t *testing.T) {
	names, err := checker(t).Names()
	if err != nil {
		t.Fatal(err)
	}
	plan, errs := resolve.BuiltinPlan(names) // MOD1.2: the wiring of the built-in modules
	if len(errs) > 0 {
		t.Fatal(&resolve.Refused{Errors: errs})
	}
	w := plan.Wiring
	if len(w.Instances()) == 0 {
		t.Error("the wiring has no instance")
	}
	for n := range names {
		if wiring.IsFamily(n) {
			if got := w.Members(n); len(got) == 0 {
				t.Errorf("the family %s has no member", n)
			}
			continue
		}
		if _, ok := w.Lead(n); !ok {
			t.Errorf("name %s has no writer or responder", n)
		}
	}
	if lead, _ := w.Lead("sentinel/check"); lead != (wiring.PortRef{Instance: "sentinel", Port: "judge"}) {
		t.Errorf("sentinel/check is answered by %v, want sentinel.judge", lead)
	}
	if lead, _ := w.Lead("settings/effective"); lead != (wiring.PortRef{Instance: "settings", Port: "effective"}) {
		t.Errorf("settings/effective is written by %v, want settings.effective", lead)
	}
}

// A checker that lives long keeps no message: after many checks its heap is near the one after its first renewal.
// It holds for few big messages as for many small ones: each kept message costs 15 times its bytes.
func TestCheckerKeepsNoMessage(t *testing.T) {
	ask := func(args string) []byte {
		return []byte(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"git","args":[` + args + `"push"],"paths":[]}`)
	}
	checkerKeepsNoMessage(t, 4000, ask(""), 200)                                                  // without the renewal: over 300 MB
	checkerKeepsNoMessage(t, 100, ask(strings.Repeat(`"se/internal/work/module.go",`, 3000)), 60) // without it: over 120 MB
}

func checkerKeepsNoMessage(t *testing.T, checks int, ask []byte, most uint64) {
	t.Helper()
	c, err := contract.New()
	if err != nil {
		t.Fatal(err)
	}
	heap := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for i := range checks {
		if err := c.Check(ask); err != nil {
			t.Fatalf("check %d: %v", i, err)
		}
	}
	if got := heap() >> 20; got > most {
		t.Errorf("the heap after %d checks of %d bytes: %d MB; want at most %d", checks, len(ask), got, most)
	}
	runtime.KeepAlive(c) // else Go frees the checker before the heap is read, and the test passes without the renewal
}

// A contract that lacks a word is refused, and not read with a word that nobody wrote: the author of a module learns it here.
// A key on a value that is no set is taken, and has no effect.
func TestAContractThatLacksAWordIsRefused(t *testing.T) {
	const ask, answers, does = `asks: "request", `, `answers: "answer", `, `does: "x", `
	for src, taken := range map[string]bool{
		`#requests: "zoo/a": {` + ask + answers + does + `}`:                   true,
		`#requests: "zoo/a": {` + answers + does + `}`:                         false,
		`#requests: "zoo/a": {` + ask + does + `}`:                             false,
		`#requests: "zoo/a": {` + ask + answers + `}`:                          false,
		`#values: "zoo/v": {type: "item", holds: "x"}`:                         true,
		`#values: "zoo/v": {type: "item"}`:                                     false,
		`#values: "zoo/v": {holds: "x"}`:                                       false,
		`#values: "zoo/v": {type: "item", holds: "x", many: "set"}`:            false,
		`#values: "zoo/v": {type: "item", holds: "x", many: "set", key: "k"}`:  true,
		`#values: "zoo/v": {type: "item", holds: "x", many: "list", key: "k"}`: true,
		`#values: "zoo/v": {type: "item", holds: "x", key: "k"}`:               true,
	} {
		c, err := contract.CompileWith(msg.ContractsCUE, append(contract.Own(), contract.File{Name: "zoo/contract.cue", Src: src}))
		if err == nil {
			_, err = c.Names()
		}
		if (err == nil) != taken {
			t.Errorf("%s: %v; want it taken: %v", src, err, taken)
		}
	}
}

// Of two broken lists the refusal names the same one each time: the values.
func TestTheFirstBrokenListIsNamed(t *testing.T) {
	c, err := contract.Compile("values: a: string\nrequests: b: string\n")
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		if _, err := c.Names(); err == nil || !strings.Contains(err.Error(), "the values of the contracts do not read") {
			t.Fatalf("%v; want the values named", err)
		}
	}
}

// MOD1.4: contracts that do not compile are refused with the file and the line of the fault, whichever file it stands in: that of a module of
// SE, the shared one, or that of a module beside SE's own.
func TestTheRefusalNamesTheFileAndTheLine(t *testing.T) {
	const doc = "internal/sedoc/contract.cue"
	lineOf := func(src, part string) int { return strings.Count(src[:strings.Index(src, part)], "\n") + 1 }
	planted := func(name, old, now string) []contract.File {
		files := contract.Own()
		i := slices.IndexFunc(files, func(f contract.File) bool { return f.Name == name })
		if i < 0 || !strings.Contains(files[i].Src, old) {
			t.Fatalf("no %q in %s", old, name)
		}
		files[i].Src = strings.Replace(files[i].Src, old, now, 1)
		return files
	}
	own := contract.Own()[slices.IndexFunc(contract.Own(), func(f contract.File) bool { return f.Name == doc })].Src
	for what, c := range map[string]struct {
		catalog string
		files   []contract.File
		want    string
	}{
		"a word of nobody":  {msg.ContractsCUE, planted(doc, "path: #DocPath, state?", "path: #NoSuch, state?"), fmt.Sprintf("(se/%s:%d)", doc, lineOf(own, "path: #DocPath, state?"))},
		"a brace too many":  {msg.ContractsCUE, planted(doc, "#requests: \"doc/patch\"", "}\n#requests: \"doc/patch\""), fmt.Sprintf("(se/%s:%d)", doc, lineOf(own, "#requests: \"doc/patch\""))},
		"the shared file":   {msg.ContractsCUE + "\n#X: #NoSuch\n", contract.Own(), fmt.Sprintf("(%s:%d)", msg.Contracts, strings.Count(msg.ContractsCUE, "\n")+2)},
		"another module":    {msg.ContractsCUE, append(contract.Own(), contract.File{Name: "zoo/contract.cue", Src: "package msg\n\n#requests: \"zoo/x\": {\n}\n}\n"}), "(zoo/contract.cue:5)"},
		"two that conflict": {msg.ContractsCUE, append(contract.Own(), contract.File{Name: "zoo/contract.cue", Src: "package msg\n\n#values: \"trace/current\": {type: \"item\"}\n"}), "zoo/contract.cue:3"},
	} {
		_, err := contract.CompileWith(c.catalog, c.files)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want %s in it", what, err, c.want)
		}
	}
}

// One half-written entry of keeps is a refusal. Without it no type would keep its stamp fields, and nobody would know.
func TestAHalfWrittenKeepsIsRefused(t *testing.T) {
	for name, src := range map[string]string{"no value": "keeps: more: always: [string]\n", "no list": "keeps: more: always: \"source\"\n"} {
		_, err := contract.CompileWith(msg.ContractsCUE, append(contract.Own(), contract.File{Name: "contract.cue", Src: src}))
		if ref, ok := err.(*msg.Refusal); !ok || !strings.Contains(ref.Cause, "keeps, the stamp fields") {
			t.Errorf("%s: %v; want a refusal that names keeps", name, err)
		}
	}
}
