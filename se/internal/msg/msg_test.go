package msg

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const contractsDir = "../../../ch6/i2/contracts/"

func intp(i int) *int { return &i }

// samples gives one message per type, with every field set.
func samples() map[string]Message {
	at := Stamp{At: "2026-12-14T09:12:03.120Z", Source: "checks"}
	return map[string]Message{
		"session": &Session{Stamp: at, Event: "start", Session: "s1", Role: "worker", Package: "MSG1.1", Harness: "claude"},
		"action": &Action{Stamp: at, Actor: "agent", Via: "hook", Tool: "Bash", Args: []string{"go", "test"},
			Paths: []string{"se/"}, Act: "push", Proof: "typed command"},
		"verdict": &Verdict{Stamp: at, Allow: false, Cause: "a shell pipe", Expectation: "a plain command",
			Remedy: "write a file and run it", Reason: "shell rule 3", Guard: "shell", Override: "o1"},
		"request": &Request{Stamp: at, Kind: "cfg/set", Args: map[string]any{"key": "a", "n": 2.0}, Actor: "person",
			Proof: "page button", Session: "s1"},
		"answer": &Answer{Stamp: at, Text: "done", NeedsPerson: true, Link: "se help x", Choices: []string{"yes", "no"},
			Lines: []string{"one", "two"}},
		"finding": &Finding{Stamp: at, ID: "f1", Rule: "links.missing", Severity: "error", Path: "docs/plan.md", Line: 14,
			Step: "6.3", Cause: "link [[F99]] names no item", Expectation: "every link names an existing item",
			Remedy: "fix the link or add F99", Link: "se help links.missing"},
		"item": &Item{Stamp: at, Path: "F12.md", Template: "feature/1", Hash: "abc",
			Fields: map[string]any{"id": "F12", "tags": []any{"a"}}, Body: "text"},
		"state":    &State{Stamp: at, Kind: "status", Values: map[string]any{"green": 3.0}},
		"settings": &Settings{Stamp: Stamp{At: at.At}, Key: "k", Value: "v", Origin: "project", By: "person", Why: "w", Was: 1.0},
		"step": &Step{Stamp: at, ID: "6.3", Kind: "gate", State: "open", Guidance: []string{"g"}, Tools: []string{"t"},
			Parameters: map[string]any{"p": true}, Templates: map[string]string{"feature": "1"}, OpenPoints: intp(0),
			Changes: []string{"CR-1"}, Fixes: []string{"fix"}},
		"trace": &Trace{Stamp: at, Links: map[string][]string{"F1": {"Q1"}}, Orphans: []string{"F2"},
			Suspects: map[string][]string{"F3": {"Q2"}}, Clipped: []string{"F4"}},
		"result": &Result{Stamp: at, Test: "T1", Inputs: "h1", Pass: true, Duration: 0.5, GreenPoints: []string{"g1"}},
		"package": &Package{Stamp: at, ID: "MSG1.1", State: "taken", Taker: "w1", Issue: "#3", Branch: "b",
			OutputHash: "h", Since: "s", Stream: "hub", Reviewer: "r", SyncPoints: []string{"x"}, GreenPoints: []string{"y"}},
		"log":  &Log{Stamp: at, Session: "s1", Kind: "operation", Text: "ran", Step: "7.2", Tokens: intp(0)},
		"note": &Note{Stamp: at, ID: "n1", Session: "s1", Step: "7.2", Path: "p", Text: "t", Disposition: "applied", Op: "keep"},
	}
}

// refusal checks that err is a refusal with its three Q5 parts, and gives it.
func refusal(t *testing.T, err error) *Refusal {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("want a refusal, got %v", err)
	}
	if r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Fatalf("refusal lacks a part: %+v", r)
	}
	return r
}

// encoded gives the JSON of the sample of name as a map, so that a test can plant a fault.
func encoded(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := Encode(samples()[name])
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// dec gives the error of Decode.
func dec(b []byte) error { _, err := Decode(b); return err }

func marshal(t *testing.T, m map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRoundTrip(t *testing.T) {
	for name, m := range samples() {
		t.Run(name, func(t *testing.T) {
			b, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			var keys map[string]any
			if err := json.Unmarshal(b, &keys); err != nil {
				t.Fatal(err)
			}
			for f := range Fields(m) {
				if _, ok := keys[f]; !ok {
					t.Errorf("the sample leaves %q unset: %s", f, b)
				}
			}
			if keys["type"] != name || keys["v"] != 1.0 {
				t.Errorf("stamp: type %v v %v, want %s 1", keys["type"], keys["v"], name)
			}
			got, err := Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, m) {
				t.Errorf("round trip changed the message:\n got %#v\nwant %#v", got, m)
			}
			b2, err := Encode(got)
			if err != nil || string(b2) != string(b) {
				t.Errorf("second encode differs: %v\n%s\n%s", err, b2, b)
			}
		})
	}
}

func TestEveryTypeHasASample(t *testing.T) {
	s := samples()
	types := Types()
	if len(types) != 15 {
		t.Errorf("Types gives %d types, want 15: %v", len(types), types)
	}
	for _, name := range types {
		m, ok := New(name)
		if !ok {
			t.Errorf("New(%q) gives no message", name)
			continue
		}
		if m.Stamped().Type != name || m.Stamped().V != Version(name) {
			t.Errorf("New(%q) stamps %+v", name, *m.Stamped())
		}
		if reflect.TypeOf(m) != reflect.TypeOf(s[name]) {
			t.Errorf("type %q: New gives %T, the sample is %T", name, m, s[name])
		}
	}
	if len(s) != len(types) {
		t.Errorf("%d samples for %d types", len(s), len(types))
	}
}

var (
	cueDef   = regexp.MustCompile(`^#([A-Z][A-Za-z]*): \{$`)
	cueField = regexp.MustCompile(`^\t([a-z_]+)(\?)?:`)
	cueType  = regexp.MustCompile(`^\t([a-z]+):\s+#([A-Z][A-Za-z]*)$`)
)

// cueTypes reads contracts.cue: for each message type, its fields and whether each is optional.
func cueTypes(t *testing.T) map[string]map[string]bool {
	t.Helper()
	f, err := os.Open(contractsDir + "contracts.cue")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	defs := map[string]map[string]bool{}
	names := map[string]string{} // type name -> definition
	var cur map[string]bool
	inTypes := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "#types: {":
			inTypes = true
		case inTypes && line == "}":
			inTypes = false
		case inTypes:
			if m := cueType.FindStringSubmatch(line); m != nil {
				names[m[1]] = m[2]
			}
		case cueDef.MatchString(line):
			cur = map[string]bool{}
			defs[cueDef.FindStringSubmatch(line)[1]] = cur
		case line == "}":
			cur = nil
		case cur != nil && line == "\t#Stamp":
			for k, opt := range map[string]bool{"type": false, "v": false, "at": true, "source": true} {
				if _, ok := cur[k]; !ok {
					cur[k] = opt
				}
			}
		case cur != nil:
			if m := cueField.FindStringSubmatch(line); m != nil {
				cur[m[1]] = m[2] == "?" // a field of the body is stronger than the stamp's (CUE unifies them)
			}
		}
	}
	if len(names) == 0 {
		t.Fatal("contracts.cue: no #types block found")
	}
	out := map[string]map[string]bool{}
	for n, d := range names {
		if defs[d] == nil {
			t.Fatalf("contracts.cue: #%s of type %s not found", d, n)
		}
		out[n] = defs[d]
	}
	return out
}

func TestFieldsMatchContracts(t *testing.T) {
	for name, want := range cueTypes(t) {
		m, ok := New(name)
		if !ok {
			t.Errorf("contracts.cue has type %s; msg lacks it", name)
			continue
		}
		got := Fields(m)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("type %s: Go fields (field: optional) %v\n contracts.cue %v", name, got, want)
		}
	}
	if n := len(cueTypes(t)); n != len(Types()) {
		t.Errorf("contracts.cue has %d types, msg has %d", n, len(Types()))
	}
}

func TestVersionsMatchContracts(t *testing.T) {
	b, err := os.ReadFile(contractsDir + "contracts.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Types map[string]struct{ V int } `json:"types"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for n, v := range c.Types {
		want = append(want, n)
		if Version(n) != v.V {
			t.Errorf("type %s: version %d, contracts.json says %d", n, Version(n), v.V)
		}
	}
	got = append(got, Types()...)
	sort.Strings(want)
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("types %v, contracts.json %v", got, want)
	}
}

func TestNewerVersionRefused(t *testing.T) {
	for name := range samples() {
		m := encoded(t, name)
		m["v"] = 2
		_, err := Decode(marshal(t, m))
		r := refusal(t, err)
		if !strings.Contains(r.Cause, name) || !strings.Contains(r.Cause, "2") || !strings.Contains(r.Remedy, "update se") {
			t.Errorf("%s: refusal does not name the type, the version and the update: %+v", name, r)
		}
		var into Message = reflect.New(reflect.TypeOf(samples()[name]).Elem()).Interface().(Message)
		refusal(t, DecodeInto(marshal(t, m), into))
	}
}

func TestOlderVersionRefused(t *testing.T) {
	m := encoded(t, "finding")
	m["v"] = 0
	refusal(t, dec(marshal(t, m)))
	delete(m, "v")
	r := refusal(t, dec(marshal(t, m)))
	if !strings.Contains(r.Cause, "v") {
		t.Errorf("cause does not name v: %+v", r)
	}
	m["v"] = 1.5
	refusal(t, dec(marshal(t, m)))
}

func TestUnknownTypeRefused(t *testing.T) {
	for _, typ := range []any{"page", "", nil, 3} {
		m := encoded(t, "note")
		m["type"] = typ
		if typ == nil {
			delete(m, "type")
		}
		refusal(t, dec(marshal(t, m)))
	}
	refusal(t, dec([]byte("not json")))
	refusal(t, dec([]byte(`[1]`)))
}

func TestDecodeIntoWrongType(t *testing.T) {
	b, err := Encode(samples()["finding"])
	if err != nil {
		t.Fatal(err)
	}
	r := refusal(t, DecodeInto(b, &Session{}))
	if !strings.Contains(r.Cause, "finding") || !strings.Contains(r.Expectation, "session") {
		t.Errorf("refusal does not name both types: %+v", r)
	}
}

func TestUnknownFieldRefused(t *testing.T) {
	for name := range samples() {
		m := encoded(t, name)
		m["colour"] = "red"
		r := refusal(t, dec(marshal(t, m)))
		if !strings.Contains(r.Cause, `"colour"`) {
			t.Errorf("%s: cause does not name the field: %+v", name, r)
		}
	}
}

func TestCheckRules(t *testing.T) {
	cases := []struct {
		typ   string
		plant func(m map[string]any)
		field string // the field the cause names
	}{
		{"finding", func(m map[string]any) { m["cause"] = "" }, "cause"},
		{"finding", func(m map[string]any) { delete(m, "remedy") }, "remedy"},
		{"finding", func(m map[string]any) { m["severity"] = "fatal" }, "severity"},
		{"finding", func(m map[string]any) { m["line"] = -1 }, "line"},
		{"verdict", func(m map[string]any) { m["allow"] = false; m["expectation"] = "" }, "expectation"},
		{"step", func(m map[string]any) { m["kind"] = "gate"; m["state"] = "green" }, "state"},
		{"step", func(m map[string]any) { m["kind"] = "step"; m["state"] = "open" }, "state"},
		{"step", func(m map[string]any) { m["open_points"] = -1 }, "open_points"},
		{"step", func(m map[string]any) { m["templates"] = map[string]any{"a": ""} }, "templates"},
		{"result", func(m map[string]any) { m["duration"] = -0.1 }, "duration"},
		{"session", func(m map[string]any) { m["event"] = "pause" }, "event"},
		{"action", func(m map[string]any) { m["args"] = nil }, "args"},
		{"request", func(m map[string]any) { m["kind"] = "" }, "kind"},
		{"answer", func(m map[string]any) { m["choices"] = []any{""} }, "choices"},
		{"item", func(m map[string]any) { m["fields"] = nil }, "fields"},
		{"state", func(m map[string]any) { m["kind"] = "mood" }, "kind"},
		{"settings", func(m map[string]any) { m["source"] = "checks" }, "source"},
		{"trace", func(m map[string]any) { m["links"] = map[string]any{"F1": []any{""}} }, "links"},
		{"package", func(m map[string]any) { m["state"] = "lost" }, "state"},
		{"log", func(m map[string]any) { m["tokens"] = -3 }, "tokens"},
		{"note", func(m map[string]any) { m["op"] = "burn" }, "op"},
	}
	for _, c := range cases {
		m := encoded(t, c.typ)
		c.plant(m)
		_, err := Decode(marshal(t, m))
		r := refusal(t, err)
		if !strings.Contains(r.Cause, c.field) {
			t.Errorf("%s with a bad %s: cause does not name it: %+v", c.typ, c.field, r)
		}
	}
	allowed := encoded(t, "verdict")
	allowed["allow"], allowed["cause"], allowed["expectation"], allowed["remedy"] = true, "", "", ""
	if _, err := Decode(marshal(t, allowed)); err != nil {
		t.Errorf("an allowing verdict needs no cause: %v", err)
	}
}

func TestEncodeChecks(t *testing.T) {
	refusal(t, func() error { _, err := Encode(&Finding{}); return err }())
}

func TestRequiredListsNotNull(t *testing.T) {
	cases := map[string][]string{
		"action": {`"args":[]`, `"paths":[]`},
		"trace":  {`"links":{}`, `"orphans":[]`, `"suspects":{}`, `"clipped":[]`},
		"step":   {`"guidance":[]`, `"tools":[]`, `"parameters":{}`, `"templates":{}`},
	}
	full := samples()
	for name, wants := range cases {
		m, ok := New(name)
		if !ok {
			t.Fatalf("New(%q) gives no message", name)
		}
		// copy the sample's text fields, so that only the lists stay empty
		b, _ := json.Marshal(full[name])
		_ = json.Unmarshal(b, m)
		v := reflect.ValueOf(m).Elem()
		for i := 0; i < v.NumField(); i++ {
			if k := v.Field(i).Kind(); k == reflect.Slice || k == reflect.Map {
				v.Field(i).Set(reflect.Zero(v.Field(i).Type()))
			}
		}
		out, err := Encode(m)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, w := range wants {
			if !strings.Contains(string(out), w) {
				t.Errorf("%s: want %s in %s", name, w, out)
			}
		}
	}
}

func TestReplyAndRefusalShape(t *testing.T) {
	r := &Refusal{Cause: "c", Expectation: "e", Remedy: "r"}
	if !strings.Contains(r.Error(), "c") || !strings.Contains(r.Error(), "r") {
		t.Errorf("Error() = %q", r.Error())
	}
	b, _ := json.Marshal(Reply{Refused: r})
	if string(b) != `{"refused":{"cause":"c","expectation":"e","remedy":"r"}}` {
		t.Errorf("reply: %s", b)
	}
}

// E-5 (TL1.2, DEC-U81): a refusal with an ID gives the ID first, in its text and in JSON; one with none is as before.
func TestRefusalWithID(t *testing.T) {
	r := &Refusal{ID: "tool-no-go", Cause: "c", Expectation: "e", Remedy: "r"}
	if got := r.Error(); got != "refused: tool-no-go: c. Expected: e. Remedy: r." {
		t.Errorf("Error() = %q; want the ID first", got)
	}
	if b, _ := json.Marshal(r); !strings.HasPrefix(string(b), `{"id":"tool-no-go","cause":"c"`) {
		t.Errorf("JSON %s; want the id first", b)
	}
	r.ID = ""
	if got, b := r.Error(), mustJSON(t, r); got != "refused: c. Expected: e. Remedy: r." || strings.Contains(b, `"id"`) {
		t.Errorf("without an ID: %q %s; want no ID", got, b)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
