// Package msg holds SE's message types: the 15 records of 6.3 that cross the hub (#types of contracts.cue). An
// element depends on a record here, never on the element that writes it (MSG1 D1). The package holds records and
// their codec only; it has no code of any producer.
//
// The types are generated from contracts.cue (MSG1.4): run `go generate ./internal/msg` in se/ after a change of
// it. It is the catalog and the source (MOD1.4); ch6/i2/contracts/contracts.cue is the record of chapter 6. The rules of each type are checked by CUE itself, in
// the package msg/contract; this package checks only the frame of a message: its type, its version and its fields.
package msg

//go:generate go tool cue exp gengotypes .

import (
	_ "embed"
	"reflect"
	"strings"
)

// ContractsCUE is the catalog that SE is built with. msg/contract compiles it. SE does not embed the examples.
//
//go:embed contracts.cue
var ContractsCUE string

// Message is one of the 15 message types.
type Message interface{ message() }

func (*Session) message()  {}
func (*Action) message()   {}
func (*Verdict) message()  {}
func (*Request) message()  {}
func (*Answer) message()   {}
func (*Finding) message()  {}
func (*Item) message()     {}
func (*State) message()    {}
func (*Settings) message() {}
func (*Step) message()     {}
func (*Trace) message()    {}
func (*Result) message()   {}
func (*Package) message()  {}
func (*Log) message()      {}
func (*Note) message()     {}

// StampOf gives the stamp fields of m: its type, its version, and the hub's time and source (#Stamp).
func StampOf(m Message) Stamp {
	v := reflect.ValueOf(m).Elem()
	return Stamp{Type: v.FieldByName("Type").String(), V: int(v.FieldByName("V").Int()),
		At: v.FieldByName("At").String(), Source: v.FieldByName("Source").String()}
}

// SetStamp sets the stamp fields of m.
func SetStamp(m Message, s Stamp) {
	v := reflect.ValueOf(m).Elem()
	v.FieldByName("Type").SetString(s.Type)
	v.FieldByName("V").SetInt(int64(s.V))
	v.FieldByName("At").SetString(s.At)
	v.FieldByName("Source").SetString(s.Source)
}

// Field gives the text field of m whose JSON name is field; "" when m has none.
func Field(m Message, field string) string {
	v := reflect.ValueOf(m).Elem()
	for i := range v.NumField() {
		if name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ","); name == field && v.Field(i).Kind() == reflect.String {
			return v.Field(i).String()
		}
	}
	return ""
}

// Reply is the hub's reply to a request: an answer, or a refusal (#Reply). Exactly one of the two is set. CUE
// gives no Go type of a disjunction, so it is written here.
type Reply struct {
	Answer  any      `json:"answer,omitempty"`
	Refused *Refusal `json:"refused,omitempty"`
}
