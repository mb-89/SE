// Package contract checks messages with the contracts themselves: it compiles the copy of contracts.cue that SE is
// built with (msg.ContractsCUE), joined with the contract.cue of each module (Own), and unifies each message with the definition of its type in #types (MSG1.4). It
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
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/parser"

	"se"
	"se/internal/errid"
	"se/internal/msg"
	"se/internal/msg/wiring"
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
	keeps map[string]kept // by type
	hash  string          // of the source it was compiled from
	runs  atomic.Int64    // how many messages were checked
}

// kept are the stamp fields that a type keeps: always, and in an answer (MOD1.10).
type kept struct{ Always, Answer []string }

// Runs gives the number of messages checked so far: a test holds the cost of a step with it.
func (c *Checker) Runs() int64 { return c.runs.Load() }

// Hash gives the hash of the contracts the checker holds: two checkers with one hash accept the same messages.
func (c *Checker) Hash() string { return c.hash }

// New compiles the contracts SE is built with.
func New() (*Checker, error) { return CompileWith(msg.ContractsCUE, Own()) }

// Compile compiles contracts given as CUE source. Tests use it for planted contracts; SE uses New.
func Compile(src string) (*Checker, error) { return CompileWith(src, nil) }

// CompileWith compiles a catalog joined with files, such as those of Own and of the modules beside SE's own.
func CompileWith(catalog string, files []File) (*Checker, error) {
	src := Source(catalog, files)
	ctx := cuecontext.New()
	root := ctx.CompileString(src, cue.Filename("contracts.cue"))
	if err := root.Err(); err != nil {
		return nil, msg.Refuse(errid.MsgContractCompile,
			"the contracts SE is built with do not compile: "+err.Error()+at(err, catalog, files),
			"contracts.cue compiles with the CUE of this se",
			"fix the file that the cause names, and run go generate ./internal/msg").See(msg.Contracts)
	}
	sum := sha256.Sum256([]byte(src))
	c := &Checker{src: src, next: make(chan *Checker, 1), ctx: ctx, root: root, types: root.LookupPath(cue.ParsePath("#types")),
		hash: hex.EncodeToString(sum[:])}
	if root.LookupPath(cue.ParsePath("keeps")).Exists() { // a planted catalog may have none
		if err := c.read("keeps", &c.keeps); err != nil {
			return nil, msg.Refuse(errid.MsgContractCompile,
				"keeps, the stamp fields that a type keeps, does not read: "+err.Error()+at(err, catalog, files),
				"each entry of keeps has lists of fields, as always: [\"source\"]",
				"fix the file that the cause names, and run go generate ./internal/msg").See(msg.Contracts)
		}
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
	// CUE takes a missing list or map as an empty one; a message carries each regular field of its type, as msg.Encode writes it.
	missing := slices.ContainsFunc(fields, func(f string) bool {
		_, given := raw[f]
		return !given && !optional[f]
	})
	if !missing && def.Unify(whole).Validate(cue.Concrete(true)) == nil {
		return nil
	}
	return c.explain(typ, def, plain, fields, optional, raw)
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
			return msg.Refuse(errid.MsgRuleAbsent,
				fmt.Sprintf("the %s message breaks its type: field %q is %s, but a %s carries no %s", typ, f, val, typ, f),
				fmt.Sprintf("%s: absent, as %s defines it", f, msg.Contracts),
				fmt.Sprintf("fix the sender of %s so that %s is absent", typ, f)).See(msg.Contracts)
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
	slices.Sort(extra)
	if len(extra) > 0 {
		return msg.WrongField(typ, fmt.Sprintf("the %s message has the field %q, which %s v%d lacks", typ, extra[0], typ, msg.Version(typ)))
	}
	return frame(fmt.Sprintf("the %s message breaks a rule of its type that no field shows", typ))
}

// describe words the break of field f, whose schema is eff and whose value is val.
func (c *Checker) describe(typ, f string, eff cue.Value, val json.RawMessage, present bool) error {
	isNull := !present || bytes.Equal(bytes.TrimSpace(val), []byte("null"))
	fail := func(id errid.ID, cause, want string) error {
		return msg.Refuse(id,
			fmt.Sprintf("the %s message breaks its type: field %q %s", typ, f, cause),
			fmt.Sprintf("%s: %s, as %s defines it", f, want, msg.Contracts),
			fmt.Sprintf("fix the sender of %s so that %s is %s", typ, f, want)).See(msg.Contracts)
	}
	switch k := eff.IncompleteKind(); {
	case k == cue.StringKind:
		if vs := c.enum(eff); len(vs) > 0 {
			var s string
			_ = json.Unmarshal(val, &s)
			return fail(errid.MsgRuleEnum, fmt.Sprintf("is %q", s), fmt.Sprintf("one of %q", vs))
		}
		if c.refuses(eff, `""`) {
			return fail(errid.MsgRuleText, "is empty or missing", "text that is not empty")
		}
	case k == cue.ListKind && isNull, k == cue.StructKind && isNull:
		return fail(errid.MsgRuleGiven, "is null or missing", "a list or a map, which may be empty")
	case k == cue.ListKind:
		if e := eff.LookupPath(cue.MakePath(cue.AnyIndex)); e.IncompleteKind() == cue.StructKind {
			return fail(errid.MsgRuleEntry, "has an entry of another form", "a list of entries with the fields that the type of its entries has")
		} else if c.refuses(e, `""`) {
			return fail(errid.MsgRuleEntry, "has an empty entry", "a list of texts that are not empty")
		}
	case k == cue.StructKind:
		switch eff.LookupPath(cue.MakePath(cue.AnyString)).IncompleteKind() {
		case cue.StringKind:
			return fail(errid.MsgRuleEntry, "has an empty entry", "a map of texts that are not empty")
		case cue.ListKind:
			return fail(errid.MsgRuleEntry, "has an empty entry", "a list of texts that are not empty")
		}
	case k&cue.NumberKind != 0 && k&^cue.NumberKind == 0 && !isNull:
		if op, bound := lowerBound(eff); op != "" {
			var n float64
			_ = json.Unmarshal(val, &n)
			return fail(errid.MsgRuleBound, fmt.Sprintf("is %v", n), "a number "+op+" "+bound)
		}
	}
	if !present {
		return fail(errid.MsgRuleMissing, "is missing", "a value of kind "+eff.IncompleteKind().String())
	}
	return fail(errid.MsgRuleKind, "is "+string(val), "a value of kind "+eff.IncompleteKind().String())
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

// enum gives the values v takes, in the order of its widest disjunction of strings. A rule of #types
// that narrows a field (a step's state by its kind) leaves out the values it refuses.
func (c *Checker) enum(v cue.Value) []string {
	return slices.DeleteFunc(widest(v), func(s string) bool { return c.refuses(v, strconv.Quote(s)) })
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
	return msg.Refuse(errid.MsgContractFrame, cause,
		`a JSON object with "type", "v" and the fields of a type of `+msg.Contracts,
		"send a message that msg.Encode wrote").See(msg.Contracts)
}

// Names gives the standard names of the contracts: each value with its type, each request with the types it asks
// and answers.
func (c *Checker) Names() (wiring.Names, error) {
	out := wiring.Names{}
	for _, k := range [][2]string{{"values", wiring.KindValue}, {"requests", wiring.KindRequest}} { // in this order, so that a refusal is the same each time
		part, kind := k[0], k[1]
		var entries map[string]struct {
			Type, Asks, Answers, Group, Count string
			Event, Each                       bool
			Wait, Stuck                       int // seconds
		}
		if err := c.read(part, &entries); err != nil {
			return nil, msg.Refuse(errid.MsgContractNames, "the "+part+" of the contracts do not read: "+err.Error(),
				"every "+part+" entry of contracts.cue is concrete",
				"fix it in the contract.cue of the module that answers or writes the name, or in its examples.cue").See(msg.Contracts)
		}
		for n, e := range entries {
			if _, twice := out[n]; twice {
				return nil, msg.Refuse(errid.MsgContractNames, n+" is a value and a request",
					"a name is either a value or a request", "rename one of the two in contracts.cue").See(msg.Contracts)
			}
			out[n] = wiring.Name{Kind: kind, Type: e.Type + e.Asks, Answers: e.Answers, Group: e.Group, Count: e.Count, Event: e.Event,
				Each: e.Each, Wait: time.Duration(e.Wait) * time.Second, Stuck: time.Duration(e.Stuck) * time.Second}
		}
	}
	return out, nil
}

// read reads the list name of the concrete view into v.
func (c *Checker) read(name string, v any) error {
	b, err := c.root.LookupPath(cue.ParsePath(name)).MarshalJSON()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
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
	return c.keeps[typ].Always, c.keeps[typ].Answer
}

// Export gives the concrete view of the contracts as JSON, as `cue export` writes it: the names, their examples
// and their error cases. The contract tests read it (tests/contracts).
func (c *Checker) Export() ([]byte, error) {
	return c.root.MarshalJSON()
}

// File is one CUE file to join to the catalog, such as the examples of a module: its path below se/ and its source.
type File struct{ Name, Src string }

// Source gives the source of a catalog joined with files.
func Source(catalog string, files []File) string {
	for _, f := range files {
		catalog += "\n" + Join(f.Name, f.Src)
	}
	return catalog
}

// Own gives the contract.cue of each module of SE, sorted: the names that it answers and writes, joined to the catalog. The patterns name
// no module (DEC-U88).
func Own() []File { return Below(se.Modules(), "contract.cue") }

// Below gives the files of the name in the folders of the modules below root, the module root se/, sorted. One that does not read has no text.
func Below(root fs.FS, name string) []File {
	var out []File
	for _, p := range []string{"internal/*/", "internal/io/*/", "tools/*/"} {
		m, _ := fs.Glob(root, p+name) // the patterns are valid, so Glob cannot fail
		for _, f := range m {
			b, _ := fs.ReadFile(root, f)
			out = append(out, File{Name: f, Src: string(b)})
		}
	}
	slices.SortFunc(out, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// at names the files and the lines of the error of a source joined of the catalog and files; "" where the error has no place. Two values that
// conflict have a place each, and either can be the wrong one. A file that does not read alone is the one: in the joined source its fault
// shows up in a later file.
func at(err error, catalog string, files []File) string {
	all := append([]File{{strings.TrimPrefix(msg.Contracts, "se/"), catalog}}, files...)
	place := func(f File, line int) string {
		if strings.HasPrefix(f.Name, "internal/") || strings.HasPrefix(f.Name, "tools/") {
			f.Name = "se/" + f.Name
		}
		return fmt.Sprintf("%s:%d", f.Name, line)
	}
	for _, f := range all {
		if _, err := parser.ParseFile(f.Name, f.Src); err != nil {
			if ps := errors.Positions(err); len(ps) > 0 {
				return " (" + place(f, ps[0].Line()) + ")"
			}
		}
	}
	var out []string
	for _, p := range errors.Positions(err) {
		line := p.Line()
		for _, f := range all {
			n := strings.Count(f.Src, "\n") + 1
			if line <= n {
				if at := place(f, line); !slices.Contains(out, at) {
					out = append(out, at)
				}
				break
			}
			line -= n
		}
	}
	if len(out) == 0 {
		return ""
	}
	return " (" + strings.Join(out, ", ") + ")"
}

// Join gives the source of a file to join to the catalog: its package clause becomes a comment that names the file, so
// that the joined source has one package clause.
func Join(name, src string) string {
	return strings.Replace("\n"+src, "\npackage msg\n", "\n// "+name+"\n", 1)[1:]
}
