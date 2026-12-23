package msg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"

	"se/internal/errid"
)

// Contracts is the file that defines the types. Refusals name it.
const Contracts = "se/internal/msg/contracts.cue"

// typeNames are the names of the message types, sorted. A function, not a table: SE keeps no package state.
func typeNames() []string {
	return []string{"action", "answer", "finding", "item", "log", "note", "package", "request", "result", "run", "session",
		"settings", "state", "step", "trace", "verdict"}
}

// newEmpty gives a new, empty message of the type name, or nil.
func newEmpty(name string) Message {
	switch name {
	case "session":
		return &Session{}
	case "action":
		return &Action{}
	case "verdict":
		return &Verdict{}
	case "request":
		return &Request{}
	case "answer":
		return &Answer{}
	case "finding":
		return &Finding{}
	case "item":
		return &Item{}
	case "state":
		return &State{}
	case "settings":
		return &Settings{}
	case "step":
		return &Step{}
	case "trace":
		return &Trace{}
	case "result":
		return &Result{}
	case "package":
		return &Package{}
	case "log":
		return &Log{}
	case "note":
		return &Note{}
	case "run":
		return &Run{}
	}
	return nil
}

// Types gives the names of the message types, sorted.
func Types() []string {
	return typeNames()
}

// New gives a new, empty message of the type name, stamped with its type and version.
func New(name string) (Message, bool) {
	m := newEmpty(name)
	if m == nil {
		return nil, false
	}
	SetStamp(m, Stamp{Type: name, V: Version(name)})
	return m, true
}

// Version gives the major version of the type name that this build reads and writes, or 0 for no such type. Every
// type is at version 1. A new major version of a type adds its case here and changes its `v` in contracts.cue.
func Version(name string) int {
	if newEmpty(name) == nil {
		return 0
	}
	return 1
}

// NameOf gives the type name of m, or "" when m is not a message type of this package.
func NameOf(m Message) string {
	for _, n := range typeNames() {
		if reflect.TypeOf(newEmpty(n)) == reflect.TypeOf(m) {
			return n
		}
	}
	return ""
}

// Fields gives each JSON field of the type of m and whether it is optional (omitempty or omitzero). A field of an
// embedded struct is shadowed by a field of the same name further out, as in encoding/json.
func Fields(m Message) map[string]bool {
	out := map[string]bool{}
	var walk func(t reflect.Type, outer bool)
	walk = func(t reflect.Type, outer bool) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Anonymous {
				continue
			}
			tag := strings.Split(f.Tag.Get("json"), ",")
			if _, seen := out[tag[0]]; seen && !outer {
				continue
			}
			out[tag[0]] = optional(f.Tag.Get("json"))
		}
		for i := 0; i < t.NumField(); i++ {
			if f := t.Field(i); f.Anonymous {
				walk(f.Type, false)
			}
		}
	}
	walk(reflect.TypeOf(m).Elem(), true)
	return out
}

// Encode stamps m with its type and version, writes its nil required lists and maps as empty ones and writes it as
// JSON. It changes m in place. The rules of the type are checked by the receiver, with CUE (msg/contract).
func Encode(m Message) ([]byte, error) {
	name := NameOf(m)
	if name == "" {
		return nil, fmt.Errorf("msg: %T is not a message type", m)
	}
	s := StampOf(m)
	s.Type, s.V = name, Version(name)
	SetStamp(m, s)
	fillRequired(reflect.ValueOf(m).Elem())
	return json.Marshal(m)
}

// Decode reads a message of any type. It refuses, with a *Refusal, JSON that is not a message of this build: an
// unknown type, another version, or a field the type lacks. A break of a rule of the type is CUE's to find
// (msg/contract): the bus of each process checks what it receives.
func Decode(data []byte) (Message, error) {
	name, err := head(data)
	if err != nil {
		return nil, err
	}
	m, _ := New(name)
	if err := body(data, name, m); err != nil {
		return nil, err
	}
	return m, nil
}

// DecodeInto reads a message into m, and refuses a message of another type.
func DecodeInto(data []byte, m Message) error {
	want := NameOf(m)
	if want == "" {
		return fmt.Errorf("msg: %T is not a message type", m)
	}
	name, err := head(data)
	if err != nil {
		return err
	}
	if name != want {
		return Refuse(errid.MsgType,
			fmt.Sprintf("the message is a %s, not a %s", name, want),
			fmt.Sprintf("a %s message on this name", want),
			"bind the port to a name of the right type in the wiring file, or fix the sender")
	}
	return body(data, name, m)
}

// head reads the stamp's type and version, and refuses an unknown type or a version that this build does not read.
func head(data []byte) (string, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return "", Refuse(errid.MsgContractFrame,
			"the message is not a JSON object: "+err.Error(),
			`a JSON object with "type" and "v"`,
			"send a message that msg.Encode wrote")
	}
	var name string
	if t, ok := raw["type"]; !ok || json.Unmarshal(t, &name) != nil || newEmpty(name) == nil {
		return "", Refuse(errid.MsgType,
			fmt.Sprintf("the message type %s is not a type of this se", string(raw["type"])),
			"type is one of "+strings.Join(Types(), ", "),
			"send a known type; if a newer se sent it, update se on this machine").See(Contracts)
	}
	want := Version(name)
	var v float64
	rv, ok := raw["v"]
	if !ok || json.Unmarshal(rv, &v) != nil || v != math.Trunc(v) {
		return "", Refuse(errid.MsgContractFrame,
			fmt.Sprintf("the %s message has no whole version: v is %s", name, orNone(rv)),
			fmt.Sprintf("v is %d", want),
			fmt.Sprintf("the sender must stamp v %d; send the message with msg.Encode", want)).See(Contracts)
	}
	switch {
	case int(v) > want:
		return "", Refuse(errid.MsgVersion,
			fmt.Sprintf("%s v%d is newer than this se reads (v%d)", name, int(v), want),
			fmt.Sprintf("%s with v %d", name, want),
			"update se on this machine, so that every process on the hub reads the same versions").See(Contracts)
	case int(v) < want:
		return "", Refuse(errid.MsgVersion,
			fmt.Sprintf("%s v%d is older than this se reads (v%d)", name, int(v), want),
			fmt.Sprintf("%s with v %d", name, want),
			"update se for the sender, so that it stamps v "+fmt.Sprint(want)).See(Contracts)
	}
	return name, nil
}

func orNone(b json.RawMessage) string {
	if b == nil {
		return "missing"
	}
	return string(b)
}

// body decodes data into m strictly.
func body(data []byte, name string, m Message) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(m); err != nil {
		cause := fmt.Sprintf("the %s message does not fit its type: %v", name, err)
		if f, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			cause = fmt.Sprintf("the %s message has the field %s, which %s v%d lacks", name, f, name, Version(name))
		}
		return Refuse(errid.MsgRuleField,
			cause,
			fmt.Sprintf("the fields of %s v%d, as %s defines them", name, Version(name), Contracts),
			fmt.Sprintf("fix the sender of %s; a new field needs a new version of %s in %s and in se",
				name, name, Contracts)).See(Contracts)
	}
	return nil
}

// fillRequired sets each nil slice or map of v that is not optional (no omitempty or omitzero) to an empty one, so that it
// encodes as [] or {} and not as null.
func fillRequired(v reflect.Value) {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f, fv := t.Field(i), v.Field(i)
		if optional(f.Tag.Get("json")) {
			continue
		}
		switch fv.Kind() {
		case reflect.Slice:
			if fv.IsNil() {
				fv.Set(reflect.MakeSlice(fv.Type(), 0, 0))
			}
		case reflect.Map:
			if fv.IsNil() {
				fv.Set(reflect.MakeMap(fv.Type()))
			}
		}
	}
}

// Refuse makes a refusal: the ID of an error that a module registers, what is wrong, what is right, and the way out. It is the
// only way to one (ER1.6).
func Refuse(id errid.ID, cause, expectation, remedy string) *Refusal {
	return &Refusal{ID: id, Cause: cause, Expectation: expectation, Remedy: remedy}
}

// UnmarshalJSON reads the refusal of another program, whose ID can be one that this SE does not know.
func (r *Refusal) UnmarshalJSON(b []byte) error {
	type plain Refusal // without this method
	in := struct {
		ID string `json:"id"`
		*plain
	}{plain: (*plain)(r)}
	err := json.Unmarshal(b, &in)
	r.ID = errid.Read(in.ID)
	return err
}

// Is says whether err is the refusal with the ID. Code that treats one error in a way of its own asks this, and never the words of
// the error.
func Is(err error, id errid.ID) bool {
	var r *Refusal
	return errors.As(err, &r) && r.ID == id
}

// See gives the refusal with a link to what it is about.
func (r *Refusal) See(link string) *Refusal {
	r.Link = link
	return r
}

// With gives the refusal with what a program reads of it.
func (r *Refusal) With(detail map[string]any) *Refusal {
	r.Detail = detail
	return r
}

// Error gives the refusal as one line.
func (r *Refusal) Error() string {
	s := fmt.Sprintf("refused: %s. Expected: %s. Remedy: %s.", r.Cause, r.Expectation, r.Remedy)
	if r.ID != nil {
		s = "refused: " + r.ID.String() + ": " + strings.TrimPrefix(s, "refused: ")
	}
	if r.Link != "" {
		s += " See " + r.Link + "."
	}
	return s
}

// optional says whether a json tag marks its field optional: omitempty, or omitzero, which the generator of CUE v0.18
// writes (MSG1.7).
func optional(tag string) bool {
	opts := strings.Split(tag, ",")[1:]
	return slices.Contains(opts, "omitempty") || slices.Contains(opts, "omitzero")
}

// NoMarker is what SE says in a project without its marker, the key project: of se.yaml (stories 2 and 4): what it found, and no guess at why. It
// stands here alone: the commands, the feed of the status bar and the bar's module take it from here.
const NoMarker = "No SE marker found: SE does not manage this project"
