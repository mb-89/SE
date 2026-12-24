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
	"slices"
	"strconv"
	"strings"

	"se/internal/msg"
	"se/internal/msg/contract"
)

// T is the part of a test that the kit uses. *testing.T and *testing.B fit it. Fatalf ends the goroutine, as theirs does.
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
	Like(t, sent, fixture, Load(t, fixture))
}

// Like is Sends with the messages want of the fixture in hand, for one that no file records.
func Like(t T, sent any, fixture string, want []msg.Message) {
	t.Helper()
	var m msg.Message
	var data []byte
	var err error
	switch s := sent.(type) {
	case msg.Message:
		data, err = msg.Encode(s)
	case []byte:
		data = s
	case json.RawMessage:
		data = s
	default:
		t.Fatalf("kit: Sends takes a msg.Message or JSON bytes, not %T", sent)
	}
	if err == nil {
		m, err = msg.Decode(data)
	}
	if err == nil {
		err = contracts(t).Check(data)
	}
	if err != nil {
		t.Errorf("kit: the element sends a message that its readers refuse: %v", err)
		return
	}
	name := msg.NameOf(m)
	if wname := msg.NameOf(want[0]); name != wname {
		t.Errorf("kit: the element sends a %s message; the fixture %s holds %s messages", name, fixture, wname)
		return
	}
	got := carried(t, m)
	var closest []string
	for i, w := range want {
		var missing []string
		for f, is := range carried(t, w) {
			if is && !got[f] {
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
	slices.Sort(closest)
	t.Errorf("kit: the element's %s message lacks the fields %s that the fixture %s carries; a reader tested "+
		"against the fixture may rely on them. Send them, or record a fixture without them if no reader needs them",
		name, strings.Join(closest, ", "), fixture)
}

// Expects hands each message of a recorded fixture to an element's read function, and fails the suite when read
// gives an error. relies names the fields the reader relies on: each must be a field of the type and carried by
// some fixture of that type.
func Expects(t T, read func(msg.Message) error, fixture string, relies ...string) {
	t.Helper()
	Reads(t, read, fixture, Load(t, fixture), relies...)
}

// Reads is Expects with the messages ms of the fixture in hand, for one that no file records.
func Reads(t T, read func(msg.Message) error, fixture string, ms []msg.Message, relies ...string) {
	t.Helper()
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
	raw := members(t, m)
	raw["v"] = json.RawMessage(strconv.Itoa(msg.Version(msg.NameOf(m)) + 1))
	out, _ := json.Marshal(raw) // members read it, so it can be written
	return out
}

// members gives the JSON fields of m, as a sender writes them.
func members(t T, m msg.Message) (raw map[string]json.RawMessage) {
	t.Helper()
	data, err := msg.Encode(m)
	if err == nil {
		err = json.Unmarshal(data, &raw)
	}
	if err != nil {
		t.Fatalf("kit: %v", err)
	}
	return raw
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
	for _, p := range [][2]string{{"cause", r.Cause}, {"expectation", r.Expectation}, {"remedy", r.Remedy}} {
		if strings.TrimSpace(p[1]) == "" {
			t.Errorf("kit: the refusal has no %s (Q5): %v", p[0], err)
			return nil
		}
	}
	return r
}

// carried gives the JSON fields that m carries, without the hub's optional stamp fields.
func carried(t T, m msg.Message) map[string]bool {
	t.Helper()
	fields, out := msg.Fields(m), map[string]bool{}
	for f := range members(t, m) {
		out[f] = !fields[f] || f != "at" && f != "source"
	}
	return out
}

// inSomeFixture tells whether some fixture of the type name carries the field f.
func inSomeFixture(t T, name, f string) bool {
	t.Helper()
	return slices.ContainsFunc(Fixtures(), func(p string) bool {
		return path.Dir(p) == name && slices.ContainsFunc(Load(t, p), func(m msg.Message) bool { return carried(t, m)[f] })
	})
}

// contracts compiles the contracts SE is built with.
func contracts(t T) *contract.Checker {
	t.Helper()
	c, err := contract.New()
	if err != nil {
		t.Fatalf("kit: %v", err)
	}
	return c
}

// Check checks messages against the rules of their types in contracts.cue, as every receiver does (MSG1.4). It
// gives the first refusal, or nil. It compiles the contracts once per call.
func Check(t T, ms ...msg.Message) error {
	t.Helper()
	check := Checker(t)
	for _, m := range ms {
		if err := check(m); err != nil {
			return err
		}
	}
	return nil
}

// Checker gives a check of one message against contracts.cue that compiles the contracts once: for a test that checks many messages.
func Checker(t T) func(msg.Message) error {
	t.Helper()
	c := contracts(t)
	return func(m msg.Message) error {
		b, err := msg.Encode(m)
		if err != nil {
			return err
		}
		return c.Check(b)
	}
}
