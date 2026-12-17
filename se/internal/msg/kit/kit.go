// Package kit is the contract kit of SE's messages (MSG1 D4, Q11.c). Each element's own suite uses it to check what
// the element sends (Sends) and what it expects (Expects), against fixtures recorded per message type. The kit fails
// the suite when an element sends a field its type lacks, drops a field that a recorded message carries, or relies
// on a field that no fixture carries (MSG1 G3). Newer and Refused give the test "refuses a newer major version"
// (MSG1 G2).
//
// The fixtures are YAML files in fixtures/<type>/<name>.yaml, embedded in the kit. A file holds one message or a
// list of messages (a set value). A package that owns a value adds the fixtures its contract examples name.
package kit

import (
	"encoding/json"
	"errors"
	"path"
	"sort"
	"strings"

	"se/internal/msg"
	"se/internal/msg/contract"
)

// T is the part of a test that the kit uses. *testing.T and *testing.B fit it.
type T interface {
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// Sends checks a message that an element sent against a recorded fixture. sent is a msg.Message (the kit encodes
// it with msg.Encode, which stamps it in place) or the JSON bytes the element wrote. The suite fails when the
// message is not one of this build (a field its type lacks, another version, a broken rule), when its type is not
// the fixture's type, or when it lacks a field that every message of the fixture carries. The hub's stamp fields
// `at` and `source` are not compared: the hub sets them.
func Sends(t T, sent any, fixture string) {
	t.Helper()
	var data []byte
	switch s := sent.(type) {
	case msg.Message:
		b, err := msg.Encode(s)
		if err != nil {
			t.Errorf("kit: the element sends a message that msg.Encode refuses: %v", err)
			return
		}
		data = b
	case []byte:
		data = s
	case json.RawMessage:
		data = s
	default:
		t.Fatalf("kit: Sends takes a msg.Message or JSON bytes, not %T", sent)
		return
	}
	m, err := msg.Decode(data)
	if err == nil {
		err = checkBytes(data)
	}
	if err != nil {
		t.Errorf("kit: the element sends a message that its readers refuse: %v", err)
		return
	}
	want := Load(t, fixture)
	name := msg.NameOf(m)
	if wname := msg.NameOf(want[0]); name != wname {
		t.Errorf("kit: the element sends a %s message; the fixture %s holds %s messages", name, fixture, wname)
		return
	}
	got := carried(t, m)
	var closest []string
	for i, w := range want {
		var missing []string
		for f := range carried(t, w) {
			if !got[f] {
				missing = append(missing, f)
			}
		}
		if len(missing) == 0 {
			return
		}
		if i == 0 || len(missing) < len(closest) {
			closest = missing
		}
	}
	sort.Strings(closest)
	t.Errorf("kit: the element's %s message lacks the fields %s that the fixture %s carries; a reader tested "+
		"against the fixture may rely on them. Send them, or record a fixture without them if no reader needs them",
		name, strings.Join(closest, ", "), fixture)
}

// Expects hands each message of a recorded fixture to an element's read function, and fails the suite when read
// gives an error. relies names the fields the reader relies on: each must be a field of the type and carried by
// some fixture of that type.
func Expects(t T, read func(msg.Message) error, fixture string, relies ...string) {
	t.Helper()
	ms := Load(t, fixture)
	for i, m := range ms {
		if err := read(m); err != nil {
			t.Errorf("kit: the reader fails on message %d of the fixture %s: %v", i+1, fixture, err)
		}
	}
	name := msg.NameOf(ms[0])
	fields := msg.Fields(ms[0])
	for _, f := range relies {
		if _, ok := fields[f]; !ok {
			t.Errorf("kit: the reader relies on the field %s, which %s v%d lacks (see %s)", f, name,
				msg.Version(name), msg.Contracts)
			continue
		}
		if !inSomeFixture(t, name, f) {
			t.Errorf("kit: the reader relies on the field %s, but no fixture of %s carries it; record a fixture "+
				"with it under se/internal/msg/kit/fixtures/%s/, or do not rely on it", f, name, name)
		}
	}
}

// Newer gives the first message of a fixture as JSON, with its version one above the version this build reads. A
// reader or responder must refuse it with cause, expectation and remedy (see Refused).
func Newer(t T, fixture string) []byte {
	t.Helper()
	m := Load(t, fixture)[0]
	data, err := msg.Encode(m)
	if err != nil {
		t.Fatalf("kit: the fixture %s does not encode: %v", fixture, err)
		return nil
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("kit: the fixture %s: %v", fixture, err)
		return nil
	}
	raw["v"] = msg.Version(msg.NameOf(m)) + 1
	out, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("kit: the fixture %s: %v", fixture, err)
		return nil
	}
	return out
}

// Refused checks that err is, or wraps, a *msg.Refusal with a cause, an expectation and a remedy (Q5), and gives
// it. It fails the suite and gives nil otherwise.
func Refused(t T, err error) *msg.Refusal {
	t.Helper()
	if err == nil {
		t.Errorf("kit: want a refusal with cause, expectation and remedy (Q5), got no refusal")
		return nil
	}
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Errorf("kit: want a refusal with cause, expectation and remedy (Q5), got the plain error %v", err)
		return nil
	}
	var empty []string
	for _, p := range []struct{ name, v string }{{"cause", r.Cause}, {"expectation", r.Expectation},
		{"remedy", r.Remedy}} {
		if strings.TrimSpace(p.v) == "" {
			empty = append(empty, p.name)
		}
	}
	if len(empty) > 0 {
		t.Errorf("kit: the refusal has no %s (Q5): %v", strings.Join(empty, ", "), err)
		return nil
	}
	return r
}

// carried gives the JSON fields that m carries, without the hub's optional stamp fields.
func carried(t T, m msg.Message) map[string]bool {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("kit: %v", err)
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("kit: %v", err)
		return nil
	}
	fields := msg.Fields(m)
	out := map[string]bool{}
	for f := range raw {
		if optional := fields[f]; optional && (f == "at" || f == "source") {
			continue
		}
		out[f] = true
	}
	return out
}

// inSomeFixture tells whether some fixture of the type name carries the field f.
func inSomeFixture(t T, name, f string) bool {
	t.Helper()
	for _, p := range Fixtures() {
		if path.Dir(p) != name {
			continue
		}
		for _, m := range Load(t, p) {
			if carried(t, m)[f] {
				return true
			}
		}
	}
	return false
}

// Check checks messages against the rules of their types in contracts.cue, as every receiver does (MSG1.4). It
// gives the first refusal, or nil. It compiles the contracts once per call.
func Check(t T, ms ...msg.Message) error {
	t.Helper()
	c, err := contract.New()
	if err != nil {
		t.Fatalf("kit: %v", err)
		return err
	}
	for _, m := range ms {
		b, err := msg.Encode(m)
		if err == nil {
			err = c.Check(b)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkBytes checks one encoded message against the contracts.
func checkBytes(data []byte) error {
	c, err := contract.New()
	if err != nil {
		return err
	}
	return c.Check(data)
}

// Checker gives a check of one message against contracts.cue that compiles the contracts once: for a test that
// checks many messages.
func Checker(t T) func(msg.Message) error {
	t.Helper()
	c, err := contract.New()
	if err != nil {
		t.Fatalf("kit: %v", err)
	}
	return func(m msg.Message) error {
		b, err := msg.Encode(m)
		if err != nil {
			return err
		}
		return c.Check(b)
	}
}
