package msg

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"se/internal/errid"
)

func intp(i int) *int { return &i }

// samples gives one message per type, with every field set.
func samples() map[string]Message {
	const at, src = "2026-12-14T09:12:03.120Z", "checks"
	return map[string]Message{
		"session": &Session{At: at, Source: src, Event: "start", Session: "s1", Role: "worker", Package: "MSG1.1", Harness: "claude"},
		"action": &Action{At: at, Source: src, Actor: "agent", Via: "hook", Tool: "Bash", Args: []string{"go", "test"},
			Paths: []string{"se/"}, Act: "push", Proof: "typed command",
			Cwd: "/w/sub", Session: "s1"},
		"verdict": &Verdict{At: at, Source: src, Allow: false, Cause: "a shell pipe", Expectation: "a plain command",
			Remedy: "write a file and run it", Reason: "shell rule 3", Guard: "shell", Override: "o1"},
		"request": &Request{At: at, Source: src, Kind: "cfg/set", Args: map[string]any{"key": "a", "n": 2.0}, Actor: "person",
			Proof: "page button", Session: "s1"},
		"answer": &Answer{At: at, Source: src, Text: "done", NeedsPerson: true, Link: "se help x", Choices: []string{"yes", "no"},
			Lines: []string{"one", "two"}},
		"finding": &Finding{At: at, Source: src, ID: "f1", Rule: "chk-002", Severity: "error", Path: "docs/plan.md", Line: 14,
			Step: "6.3", Cause: "link [[F99]] names no item", Expectation: "every link names an existing item",
			Remedy: "fix the link or add F99", Link: "se help chk-002"},
		"item": &Item{At: at, Source: src, Path: "F12.md", Template: "feature/1", Hash: "abc",
			Fields: map[string]any{"id": "F12", "tags": []any{"a"}}, Body: "text"},
		"state":    &State{At: at, Source: src, Kind: "status", Values: map[string]any{"green": 3.0}},
		"settings": &Settings{At: at, Key: "k", Value: "v", Source: "project", By: "person", Why: "w", Was: 1.0, Session: "s1"},
		"step": &Step{At: at, Source: src, ID: "6.3", Kind: "gate", Name: "Contracts", State: "open", Guidance: []string{"g"}, Tools: []string{"t"}, Inputs: []string{"6.2"}, Owns: []string{"docs/"}, DefHash: "8a7e61c0f5d2", Repeatable: true, RenamedFrom: []string{"6.2b"},
			Parameters: map[string]any{"p": true}, Templates: map[string]string{"feature": "1"}, OpenPoints: []OpenPoint{},
			Changes: []string{"CR-1"}, Fixes: []string{"fix"}, Model: map[string][]string{"why": {"w"}}, Texts: map[string]string{"g": "text"}, Holds: []Hold{{In: "docs/a.md"}}},
		"trace": &Trace{At: at, Source: src, Links: map[string][]string{"F1": {"Q1"}}, Orphans: []string{"F2"},
			Suspects: map[string][]string{"F3": {"Q2"}}, Clipped: []string{"F4"}},
		"result": &Result{At: at, Source: src, Test: "T1", Inputs: "h1", Pass: true, Duration: 0.5, GreenPoints: []string{"g1"}},
		"package": &Package{At: at, Source: src, ID: "MSG1.1", State: "taken", Taker: "w1", Issue: "#3", Branch: "b",
			OutputHash: "h", Since: "s", Stream: "hub", Reviewer: "r", SyncPoints: []string{"x"}, GreenPoints: []string{"y"}},
		"log":  &Log{At: at, Source: src, Session: "s1", Kind: "operation", Text: "ran", Step: "7.2", Tokens: intp(0)},
		"note": &Note{At: at, Source: src, ID: "n1", Session: "s1", Step: "7.2", Path: "p", Text: "t", Disposition: "applied", Op: "keep"},
		"run":  &Run{At: at, Source: src, Run: "r1", Out: "b3V0", Err: "ZXJy", Needs: "program", Program: "claude", Words: []string{"-p"}, Dir: "/w", Done: true, Exit: 1},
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
	if len(types) != 16 {
		t.Errorf("Types gives %d types, want 16: %v", len(types), types)
	}
	for _, name := range types {
		m, ok := New(name)
		if !ok {
			t.Errorf("New(%q) gives no message", name)
			continue
		}
		if st := StampOf(m); st.Type != name || st.V != Version(name) {
			t.Errorf("New(%q) stamps %+v", name, st)
		}
		if reflect.TypeOf(m) != reflect.TypeOf(s[name]) {
			t.Errorf("type %q: New gives %T, the sample is %T", name, m, s[name])
		}
	}
	if len(s) != len(types) {
		t.Errorf("%d samples for %d types", len(s), len(types))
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
	r := Refuse(nil, "c", "e", "r")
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
	r := Refuse(errid.ToolsNoGo, "c", "e", "r")
	if got := r.Error(); got != "refused: cli-003: c. Expected: e. Remedy: r." {
		t.Errorf("Error() = %q; want the ID first", got)
	}
	if b, _ := json.Marshal(r); !strings.HasPrefix(string(b), `{"id":"cli-003","cause":"c"`) {
		t.Errorf("JSON %s; want the id first", b)
	}
	var back Refusal
	if err := json.Unmarshal([]byte(`{"id":"other.new","cause":"c","expectation":"e","remedy":"r","link":"l"}`), &back); err != nil ||
		back.ID.String() != "other.new" || back.Cause != "c" || back.Link != "l" {
		t.Errorf("the refusal of another program: %+v %v", back, err)
	}
	r.ID = nil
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

// The ID says which refusal it is, also behind another error, and the words do not.
func TestIsAsksTheID(t *testing.T) {
	if !Is(fmt.Errorf("read: %w", Refuse(errid.HubRuns, "other words", "e", "r")), errid.HubRuns) || Is(Refuse(errid.HubLock, "another hub runs", "e", "r"), errid.HubRuns) ||
		Is(errors.New("another hub runs"), errid.HubRuns) || Is(nil, errid.HubRuns) {
		t.Error("the refusal is not known by its ID")
	}
}
