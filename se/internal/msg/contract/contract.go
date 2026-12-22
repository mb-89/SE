// Package contract checks messages with the contracts themselves: it compiles the copy of contracts.cue that SE is
// built with (msg.ContractsCUE) and unifies each message with the definition of its type in #types (MSG1.4). It
// also gives the hub its standard names and their defaults, read from the compiled CUE: SE keeps no JSON copy.
//
// A checker is a value its owner builds once and holds: the compile takes tens of milliseconds, a check well under
// one. SE keeps no package state.
package contract

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"se/internal/msg"
)

// The IDs of the refusals of a check (DEC-U81). A search of the code for one finds the rule that gives it.
const (
	IDCompile = "msg.contract.compile" // the embedded contracts.cue does not compile: a broken build
	IDNames   = "msg.contract.names"   // the names of the contracts are not of the expected shape
	IDFrame   = "msg.contract.frame"   // the message is no JSON object of a known type
	IDText    = "msg.rule.text"        // a #Text is empty or missing
	IDEnum    = "msg.rule.enum"        // a value is not one of the values of its field
	IDEntry   = "msg.rule.entry"       // an entry of a list or a map breaks its rule
	IDGiven   = "msg.rule.given"       // a required list or map is null or missing
	IDBound   = "msg.rule.bound"       // a number is out of its bound
	IDMissing = "msg.rule.missing"     // a required field of another kind is missing
	IDKind    = "msg.rule.kind"        // a value has the wrong kind
	IDField   = "msg.rule.field"       // a field the type lacks
	IDAbsent  = "msg.rule.absent"      // a field that a rule of #types forbids here (a step's state)
)

// renewAfter is how many checks one CUE context serves, and renewBytes how many bytes of messages. A context keeps every
// value compiled in it for as long as it lives, about 80 KB per message and 15 times the bytes of a big one or more, so
// a process that lives long takes a fresh one from time to time.
const (
	renewAfter = 500
	renewBytes = 1 << 19
)

// Checker holds the compiled contracts. One check runs at a time: a CUE context is not for many goroutines.
type Checker struct {
	src   string
	mu    sync.Mutex
	used  int           // the checks since the last renewal
	bytes int           // the bytes of their messages
	fresh bool          // the fresh contracts are on their way
	next  chan *Checker // the fresh contracts, once they are compiled
	now   *Checker      // the contracts that check now; nil: this one's own
	ctx   *cue.Context
	root  cue.Value
	types cue.Value
	keeps map[string][2][]string // type -> the stamp fields it keeps: always, in an answer (MOD1.10)
	hash  string                 // of the source it was compiled from
	runs  atomic.Int64           // how many messages were checked
}

// Runs gives the number of messages checked so far: a test holds the cost of a step with it.
func (c *Checker) Runs() int64 { return c.runs.Load() }

// Hash gives the hash of the contracts the checker holds: two checkers with one hash accept the same messages.
func (c *Checker) Hash() string { return c.hash }

// New compiles the contracts SE is built with.
func New() (*Checker, error) {
	return Compile(msg.ContractsCUE)
}

// Compile compiles contracts given as CUE source. Tests use it for planted contracts; SE uses New.
func Compile(src string) (*Checker, error) {
	ctx := cuecontext.New()
	root := ctx.CompileString(src, cue.Filename("contracts.cue"))
	if err := root.Err(); err != nil {
		return nil, &msg.Refusal{ID: IDCompile,
			Cause:       "the contracts SE is built with do not compile: " + err.Error(),
			Expectation: "contracts.cue compiles with the CUE of this se",
			Remedy:      "fix se/internal/msg/contracts.cue or the examples.cue the cause names, and run go generate ./internal/msg",
			Link:        msg.Contracts}
	}
	sum := sha256.Sum256([]byte(src))
	c := &Checker{src: src, next: make(chan *Checker, 1), ctx: ctx, root: root, types: root.LookupPath(cue.ParsePath("#types")), keeps: map[string][2][]string{},
		hash: hex.EncodeToString(sum[:])}
	it, _ := root.LookupPath(cue.ParsePath("keeps")).Fields()
	for it != nil && it.Next() {
		var k [2][]string
		_ = it.Value().LookupPath(cue.ParsePath("always")).Decode(&k[0])
		_ = it.Value().LookupPath(cue.ParsePath("answer")).Decode(&k[1])
		c.keeps[it.Selector().Unquoted()] = k
	}
	return c, nil
}

// Check checks one encoded message against the CUE definition of its type. It gives nil, or a *msg.Refusal that
// names the first field, in the order of the definition, that breaks a rule.
func (c *Checker) Check(data []byte) error {
	c.runs.Add(1)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.used++
	if c.bytes += len(data); !c.fresh && (c.used >= renewAfter || c.bytes >= renewBytes) {
		c.fresh = true
		go func() {
			if n, err := Compile(c.src); err == nil {
				c.next <- n
			}
		}()
	}
	select {
	case c.now = <-c.next:
		c.used, c.bytes, c.fresh = 0, 0, false
	default:
	}
	if c.now != nil {
		return c.now.check(data)
	}
	return c.check(data)
}

// check is Check in the context of c itself.
func (c *Checker) check(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return frame("the message is not a JSON object: " + err.Error())
	}
	var typ string
	_ = json.Unmarshal(raw["type"], &typ)
	def := c.types.LookupPath(cue.MakePath(cue.Str(typ)))
	if typ == "" || !def.Exists() {
		return frame(fmt.Sprintf("the message type %s is not a type of the contracts", string(raw["type"])))
	}
	whole := c.ctx.CompileBytes(data)
	if whole.Err() != nil {
		return frame("the message does not read as CUE: " + whole.Err().Error())
	}
	plain := c.root.LookupPath(cue.MakePath(cue.Def(title(typ))))
	fields, optional := fieldsOf(plain)
	if def.Unify(whole).Validate(cue.Concrete(true)) == nil && allGiven(fields, optional, raw) {
		return nil
	}
	return c.explain(typ, def, plain, fields, optional, raw)
}

// allGiven says whether every regular field is in the message. CUE takes a missing list or map as an empty one;
// a message carries each regular field of its type, as msg.Encode writes it.
func allGiven(fields []string, optional map[string]bool, raw map[string]json.RawMessage) bool {
	for _, f := range fields {
		if _, ok := raw[f]; !ok && !optional[f] {
			return false
		}
	}
	return true
}

// explain finds the first field, in the order of the definition, that breaks a rule. A field is judged by its
// schema once the fields before it are known, as the ordered Go rules of MSG1.1 did: so a rule of #types that
// hangs on an earlier field (a verdict that refuses, a step's kind) names the later field.
func (c *Checker) explain(typ string, def, plain cue.Value, fields []string, optional map[string]bool,
	raw map[string]json.RawMessage) error {
	before := map[string]json.RawMessage{}
	for _, f := range fields {
		prefix, _ := json.Marshal(before)
		sel := cue.Str(f)
		if optional[f] {
			sel = sel.Optional()
		}
		known := def.Unify(c.ctx.CompileBytes(prefix))
		eff := known.LookupPath(cue.MakePath(sel))
		// a rule of #types that forbids the field once the fields before are known (a step's state)
		forbidden := known.Err() == nil && eff.Exists() && eff.Err() != nil
		if !forbidden && (!eff.Exists() || eff.Err() != nil) {
			// a rule of #types that the fields before do not settle yet (a disjunction): the type's own schema
			eff = plain.LookupPath(cue.MakePath(sel))
		}
		required := !optional[f]
		if r := known.LookupPath(cue.MakePath(cue.Str(f))); optional[f] && r.Exists() && r.Err() == nil {
			required, eff = true, r // a rule of #types that makes an optional field regular (a gate's state)
		}
		val, present := raw[f]
		if !present {
			if !required {
				continue
			}
			return c.describe(typ, f, eff, json.RawMessage("null"), false)
		}
		if forbidden {
			return &msg.Refusal{ID: IDAbsent,
				Cause:       fmt.Sprintf("the %s message breaks its type: field %q is %s, but a %s carries no %s", typ, f, val, typ, f),
				Expectation: fmt.Sprintf("%s: absent, as %s defines it", f, msg.Contracts),
				Remedy:      fmt.Sprintf("fix the sender of %s so that %s is absent", typ, f),
				Link:        msg.Contracts}
		}
		if eff.Unify(c.ctx.CompileBytes(val)).Validate(cue.Concrete(true)) != nil {
			return c.describe(typ, f, eff, val, true)
		}
		before[f] = val
	}
	var extra []string
	for k := range raw {
		if _, ok := optional[k]; !ok {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		return &msg.Refusal{ID: IDField,
			Cause:       fmt.Sprintf("the %s message has the field %q, which %s v%d lacks", typ, extra[0], typ, msg.Version(typ)),
			Expectation: fmt.Sprintf("the fields of %s v%d, as %s defines them", typ, msg.Version(typ), msg.Contracts),
			Remedy: fmt.Sprintf("fix the sender of %s; a new field needs a new version of %s in %s and in se",
				typ, typ, msg.Contracts),
			Link: msg.Contracts}
	}
	return frame(fmt.Sprintf("the %s message breaks a rule of its type that no field shows", typ))
}

// describe words the break of field f, whose schema is eff and whose value is val.
func (c *Checker) describe(typ, f string, eff cue.Value, val json.RawMessage, present bool) error {
	isNull := !present || bytes.Equal(bytes.TrimSpace(val), []byte("null"))
	fail := func(id, cause, want string) error {
		return &msg.Refusal{ID: id,
			Cause:       fmt.Sprintf("the %s message breaks its type: field %q %s", typ, f, cause),
			Expectation: fmt.Sprintf("%s: %s, as %s defines it", f, want, msg.Contracts),
			Remedy:      fmt.Sprintf("fix the sender of %s so that %s is %s", typ, f, want),
			Link:        msg.Contracts}
	}
	switch k := eff.IncompleteKind(); {
	case k == cue.StringKind:
		if vs := c.enum(eff); vs != nil {
			var s string
			_ = json.Unmarshal(val, &s)
			return fail(IDEnum, fmt.Sprintf("is %q", s), fmt.Sprintf("one of %q", vs))
		}
		if c.refuses(eff, `""`) {
			return fail(IDText, "is empty or missing", "text that is not empty")
		}
	case k == cue.ListKind:
		if isNull {
			return fail(IDGiven, "is null or missing", "a list or a map, which may be empty")
		}
		if e := eff.LookupPath(cue.MakePath(cue.AnyIndex)); e.IncompleteKind() == cue.StructKind {
			return fail(IDEntry, "has an entry of another form", "a list of entries with the fields that the type of its entries has")
		} else if c.refuses(e, `""`) {
			return fail(IDEntry, "has an empty entry", "a list of texts that are not empty")
		}
	case k == cue.StructKind:
		if isNull {
			return fail(IDGiven, "is null or missing", "a list or a map, which may be empty")
		}
		elem := eff.LookupPath(cue.MakePath(cue.AnyString))
		switch elem.IncompleteKind() {
		case cue.StringKind:
			return fail(IDEntry, "has an empty entry", "a map of texts that are not empty")
		case cue.ListKind:
			return fail(IDEntry, "has an empty entry", "a list of texts that are not empty")
		}
	case k&cue.NumberKind != 0 && k&^cue.NumberKind == 0:
		if !isNull {
			if op, bound := lowerBound(eff); op != "" {
				var n float64
				_ = json.Unmarshal(val, &n)
				return fail(IDBound, fmt.Sprintf("is %v", n), "a number "+op+" "+bound)
			}
		}
	}
	if !present {
		return fail(IDMissing, "is missing", "a value of kind "+eff.IncompleteKind().String())
	}
	return fail(IDKind, "is "+string(val), "a value of kind "+eff.IncompleteKind().String())
}

// title gives the definition name of a type: "finding" -> "#Finding".
func title(typ string) string { return "#" + strings.ToUpper(typ[:1]) + typ[1:] }

// refuses says whether schema refuses the JSON value v.
func (c *Checker) refuses(schema cue.Value, v string) bool {
	return schema.Unify(c.ctx.CompileString(v)).Validate(cue.Concrete(true)) != nil
}

// fieldsOf gives the regular fields of a definition in their order, and for every field whether it is optional.
func fieldsOf(def cue.Value) ([]string, map[string]bool) {
	var names []string
	optional := map[string]bool{}
	it, _ := def.Fields(cue.Optional(true))
	for it.Next() {
		n := it.Selector().Unquoted()
		names = append(names, n)
		optional[n] = it.IsOptional()
	}
	return names, optional
}

// enum gives the values v takes, in the order of its widest disjunction of strings, or nil. A rule of #types
// that narrows a field (a step's state by its kind) leaves out the values it refuses.
func (c *Checker) enum(v cue.Value) []string {
	var out []string
	for _, s := range widest(v) {
		if !c.refuses(v, strconv.Quote(s)) {
			out = append(out, s)
		}
	}
	return out
}

// widest gives the values of the widest disjunction of strings in the expression of v.
func widest(v cue.Value) []string {
	op, args := v.Expr()
	if op == cue.AndOp {
		var best []string
		for _, a := range args {
			if e := widest(a); len(e) > len(best) {
				best = e
			}
		}
		return best
	}
	if op != cue.OrOp {
		return nil
	}
	var out []string
	for _, a := range args {
		s, err := a.String()
		if err != nil {
			return nil
		}
		out = append(out, s)
	}
	return out
}

// lowerBound gives the words and the number of a lower bound of v (">=0", ">0"), or "".
func lowerBound(v cue.Value) (string, string) {
	op, args := v.Expr()
	if op == cue.AndOp {
		for _, a := range args {
			if o, b := lowerBound(a); o != "" {
				return o, b
			}
		}
		return "", ""
	}
	if len(args) != 1 {
		return "", ""
	}
	b := fmt.Sprint(args[0])
	switch op {
	case cue.GreaterThanEqualOp:
		return "of at least", b
	case cue.GreaterThanOp:
		return "above", b
	}
	return "", ""
}

// frame is the refusal of a message that cannot be checked at all.
func frame(cause string) error {
	return &msg.Refusal{ID: IDFrame, Cause: cause,
		Expectation: `a JSON object with "type", "v" and the fields of a type of ` + msg.Contracts,
		Remedy:      "send a message that msg.Encode wrote",
		Link:        msg.Contracts}
}

// Names gives the standard names of the contracts: each value with its type, each request with the types it asks
// and answers.
func (c *Checker) Names() (msg.Names, error) {
	var doc struct {
		Values map[string]struct {
			Type, Group, Count string
			Event              bool
		} `json:"values"`
		Requests map[string]struct {
			Asks, Answers string
			Wait, Stuck   int
		} `json:"requests"`
	}
	for _, part := range []string{"values", "requests"} {
		b, err := c.root.LookupPath(cue.ParsePath(part)).MarshalJSON()
		if err == nil {
			err = json.Unmarshal(b, map[string]any{"values": &doc.Values, "requests": &doc.Requests}[part])
		}
		if err != nil {
			return nil, &msg.Refusal{ID: IDNames, Cause: "the " + part + " of the contracts do not read: " + err.Error(),
				Expectation: "every " + part + " entry of contracts.cue is concrete",
				Remedy:      "run cue vet on ch6/i2/contracts and fix what it names", Link: msg.Contracts}
		}
	}
	out := msg.Names{}
	for n, v := range doc.Values {
		out[n] = msg.Name{Kind: msg.KindValue, Type: v.Type, Group: v.Group, Count: v.Count, Event: v.Event}
	}
	for n, r := range doc.Requests {
		if _, twice := out[n]; twice {
			return nil, &msg.Refusal{ID: IDNames, Cause: n + " is a value and a request",
				Expectation: "a name is either a value or a request", Remedy: "rename one of the two in contracts.cue",
				Link: msg.Contracts}
		}
		out[n] = msg.Name{Kind: msg.KindRequest, Type: r.Asks, Answers: r.Answers,
			Wait: time.Duration(r.Wait) * time.Second, Stuck: time.Duration(r.Stuck) * time.Second}
	}
	return out, nil
}

// Defaults gives the default of each value as JSON; a value without one is left out.
func (c *Checker) Defaults() map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	it, _ := c.root.LookupPath(cue.ParsePath("values")).Fields()
	for it.Next() {
		d := it.Value().LookupPath(cue.ParsePath("default"))
		if !d.Exists() {
			continue
		}
		if b, err := d.MarshalJSON(); err == nil {
			out[it.Selector().Unquoted()] = b
		}
	}
	return out
}

// Keeps gives the stamp fields the type typ keeps (MOD1.10): always on every send, answer in an answer when all of
// them are set. A type with no entry keeps none.
func (c *Checker) Keeps(typ string) (always, answer []string) {
	k := c.keeps[typ]
	return k[0], k[1]
}

// Export gives the concrete view of the contracts as JSON, as `cue export` writes it: the names, their examples
// and their error cases. The contract tests read it (tests/contracts).
func (c *Checker) Export() ([]byte, error) {
	return c.root.MarshalJSON()
}
