// Package contracts generates the contract tests that each element owes the others (AT1.4), from the contracts
// themselves: the catalog, each module's examples.cue, and the modules' ports in module.yaml. It ports the rules of
// ch6/i2/contracts63.py, which it replaces: per port direction (responder, caller, writer, reader) a fixed rule
// gives the cases, and a reader port that relies on a field no example carries gives one failing case (Q11.c).
//
// A case is done when a Go test claims it: a test function whose doc comment holds the line
// "Contract: CT.<instance>.<name>.<n>". Until then the case is pending ("not built yet"). A case claimed twice is
// an error. A test file that claims a case imports no other element's package and not the real hub (Q11.b).
//
//	go run ./tests/contracts/write    writes the table se/tests/contracts/cases.json (run it in se/)
package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/contract"
	"se/internal/resolve"
	"se/tests/cases/casegen"
)

// The places of the sources and of the table, from the root of the repository. The sources are in se/ (MOD1.4):
// the catalog, each module's examples.cue, and the wiring of the hub. ch6/i2/contracts keeps the chapter 6 record.
const (
	ContractsMD = "ch6/i2/contracts.md"
	TablePath   = "se/tests/contracts/cases.json"
	// ContractsSource is the source each case of the table names: the catalog.
	ContractsSource = "se/internal/msg/contracts.cue"
)

// exampleDirs are the folders, from the root of the repository, whose subfolders hold the examples.cue files: the
// patterns of contract.ExamplePatterns.
func exampleDirs() []string { return []string{"se/internal", "se/internal/io", "se/tools"} }

// Reader reads the sources; files.Real and files.Fake fit it.
type Reader interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}

// keyed is a JSON object with the order of its keys kept: the examples and error cases in the order of the
// contracts, as contracts63.py lists them.
type keyed[V any] struct {
	Keys []string
	Vals map[string]V
}

func (k *keyed[V]) UnmarshalJSON(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("not an object: %.60s", b)
	}
	k.Vals = map[string]V{}
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return err
		}
		var v V
		if err := d.Decode(&v); err != nil {
			return err
		}
		k.Keys = append(k.Keys, t.(string))
		k.Vals[t.(string)] = v
	}
	return nil
}

// Example is an example or an error case of a contract: only the parts the rules read.
type Example struct {
	Acts    bool     `json:"acts"`
	Refuses bool     `json:"refuses"`
	Writes  []string `json:"writes"`
	Fields  []string `json:"fields"`
	Member  string   `json:"member"` // a family's example: the member its writer writes (MOD1 D13)
}

// Contract is the contract of one standard name.
type Contract struct {
	Kind     string
	Reserved bool           `json:"reserved"`
	Commands []string       `json:"commands"`
	Actions  []string       `json:"actions"`
	Examples keyed[Example] `json:"examples"`
	Errors   keyed[Example] `json:"errors"`
}

// Instance is a module of the plan: its title and the proofs it sends for a reserved act.
type Instance struct {
	Element string
	Proof   []string
}

// Source is the loaded contracts: the contract of each name, the instances and the wiring.
type Source struct {
	Contracts map[string]Contract
	Instances map[string]Instance
	Wiring    *msg.Wiring
}

// Load reads the contracts from the repository.
func Load(r Reader) (Source, error) {
	catalog, err := r.Read(ContractsSource)
	if err != nil {
		return Source{}, fmt.Errorf("%s: %w", ContractsSource, err)
	}
	var ex, mods []contract.File
	for _, d := range exampleDirs() {
		es, err := r.List(d)
		if err != nil {
			return Source{}, fmt.Errorf("%s: %w", d, err)
		}
		for _, e := range es {
			if strings.Contains(e, ".") {
				continue // a file, not a module folder
			}
			for _, f := range []struct {
				name string
				to   *[]contract.File
			}{{"examples.cue", &ex}, {"module.yaml", &mods}} {
				p := d + "/" + e + "/" + f.name
				x, err := r.Read(p)
				if errors.Is(err, sio.ErrNotFound) {
					continue
				}
				if err != nil {
					return Source{}, fmt.Errorf("%s: %w", p, err)
				}
				*f.to = append(*f.to, contract.File{Name: p, Src: string(x)})
			}
		}
	}
	for i := range ex {
		ex[i].Name = strings.TrimPrefix(ex[i].Name, "se/")
	}
	return Parse(catalog, mods, ex...)
}

// Parse reads the contracts from the catalog and the examples (compiled with CUE, as SE does: MSG1.4) and the
// wiring from the modules' module.yaml, checked by the resolver for a project with no port changes (MOD1.2). An
// error of the check is an error here too.
func Parse(contractsCUE []byte, modules []contract.File, examples ...contract.File) (Source, error) {
	c, err := contract.CompileWith(string(contractsCUE), examples)
	if err != nil {
		return Source{}, err
	}
	names, err := c.Names()
	if err != nil {
		return Source{}, err
	}
	contractsJSON, err := c.Export()
	if err != nil {
		return Source{}, err
	}
	var ms []*resolve.Manifest
	for _, f := range modules {
		m, err := resolve.Parse(f.Name, []byte(f.Src))
		if err != nil {
			return Source{}, err
		}
		ms = append(ms, m)
	}
	plan, errs := resolve.Check(resolve.Project{}, names, ms)
	if len(errs) > 0 {
		return Source{}, &resolve.Refused{Errors: errs}
	}
	w := plan.Wiring
	var doc struct {
		Values   map[string]Contract `json:"values"`
		Requests map[string]Contract `json:"requests"`
	}
	if err := json.Unmarshal(contractsJSON, &doc); err != nil {
		return Source{}, fmt.Errorf("the export of contracts.cue: %w", err)
	}
	s := Source{Contracts: map[string]Contract{}, Instances: map[string]Instance{}, Wiring: w}
	for n, c := range doc.Values {
		c.Kind = msg.KindValue
		s.Contracts[n] = c
	}
	for n, c := range doc.Requests {
		c.Kind = msg.KindRequest
		s.Contracts[n] = c
	}
	for n, c := range doc.Values {
		if msg.IsFamily(n) {
			for _, m := range w.Members(n) {
				s.Contracts[m] = member(c, m)
			}
		}
	}
	for _, m := range plan.Modules {
		s.Instances[m.Element] = Instance{Element: m.Title, Proof: m.Proof}
	}
	return s, nil
}

// member gives the contract of a member of a family: the family's contract with the examples of that member. Its
// writer owes the cases of the member; a reader of the family owes the cases of the family (MOD1 D13).
func member(c Contract, m string) Contract {
	ex := keyed[Example]{Vals: map[string]Example{}}
	for _, k := range c.Examples.Keys {
		if e := c.Examples.Vals[k]; e.Member == m {
			ex.Keys = append(ex.Keys, k)
			ex.Vals[k] = e
		}
	}
	c.Examples = ex
	return c
}

// Case is one generated contract test. Always marks a check the kit makes on every message (it is listed, but it
// is no case and has no id). Unmet is set on a reliance no example meets: that case fails with it.
type Case struct {
	ID       string // CT.<instance>.<name>.<n>, or CT.relies.<instance>.<port>.<field>
	Instance string
	Name     string
	Dir      msg.Dir
	Text     string
	Always   bool
	Unmet    string
}

// binding is one port of an instance bound to a name.
type binding struct {
	inst string
	dir  msg.Dir
}

// bindings gives the ports bound to a name: the writer or responder, then the readers or callers in the order of
// the declarations.
func bindings(w *msg.Wiring, name string) []binding {
	var out []binding
	if p, ok := w.Lead(name); ok {
		x, _ := w.Port(p)
		out = append(out, binding{p.Instance, x.Dir})
	}
	for _, p := range w.Followers(name) {
		x, _ := w.Port(p)
		out = append(out, binding{p.Instance, x.Dir})
	}
	return out
}

// places gives the commands and page actions of a contract, for the remedy of an F64 refusal.
func places(c Contract) string {
	var p []string
	for _, x := range c.Commands {
		p = append(p, "`se "+x+"`")
	}
	for _, x := range c.Actions {
		p = append(p, `"`+x+`"`)
	}
	if len(p) == 0 {
		return "none"
	}
	return strings.Join(p, ", ")
}

func writes(e Example) string {
	if len(e.Writes) == 0 {
		return ""
	}
	return "; writes " + strings.Join(e.Writes, ", ")
}

// Generate gives the contract tests of every instance of the wiring, by the rules of contracts63.py: per instance
// in the order of the plan, per name in sorted order, per binding the rule of its direction.
func Generate(s Source) []Case {
	per := map[string]map[string][]Case{} // instance -> name -> cases
	names := make([]string, 0, len(s.Contracts))
	for n := range s.Contracts {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := s.Contracts[n]
		for _, b := range bindings(s.Wiring, n) {
			if per[b.inst] == nil {
				per[b.inst] = map[string][]Case{}
			}
			add := func(text string) {
				per[b.inst][n] = append(per[b.inst][n], Case{Instance: b.inst, Name: n, Dir: b.dir, Text: text})
			}
			always := func(text string) {
				per[b.inst][n] = append(per[b.inst][n], Case{Instance: b.inst, Name: n, Dir: b.dir, Text: text, Always: true})
			}
			ex, er := c.Examples, c.Errors
			switch b.dir {
			case msg.DirAnswer:
				for _, k := range ex.Keys {
					add(fmt.Sprintf(`Answers example "%s": the answer meets guarantee and the example; the calls are the scripted ones, in order%s`, k, writes(ex.Vals[k])))
				}
				for _, k := range er.Keys {
					if er.Vals[k].Refuses {
						add(fmt.Sprintf(`Refuses error case "%s": a refusal with Q5 that meets the case; nothing is written`, k))
					} else {
						add(fmt.Sprintf(`Answers error case "%s": the answer meets guarantee and the case%s`, k, writes(er.Vals[k])))
					}
				}
				for _, k := range ex.Keys {
					if ex.Vals[k].Acts {
						add(fmt.Sprintf(`Refuses an agent (F64): example "%s" with actor agent and no proof; a refusal with Q5 whose remedy names %s; nothing is written`, k, places(c)))
					}
				}
				add("Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)")
			case msg.DirCall:
				always("Sends within assume: the kit checks every ask the instance sends against assume")
				if c.Reserved && b.inst != "agent" {
					proof := strings.Join(s.Instances[b.inst].Proof, ", ")
					if proof == "" {
						proof = "none"
					}
					add(fmt.Sprintf("Sends proof for an act: an ask that meets act carries proof (%s)", proof))
				}
				for _, k := range ex.Keys {
					add(fmt.Sprintf(`Takes the answer of example "%s": the fake responder gives it; the caller does not fail`, k))
				}
				for _, k := range er.Keys {
					if er.Vals[k].Refuses {
						add(fmt.Sprintf(`Passes on the refusal of error case "%s": its cause, expectation and remedy reach the output unchanged (Q5)`, k))
					} else {
						add(fmt.Sprintf(`Takes the answer of error case "%s"`, k))
					}
				}
			case msg.DirOut:
				for _, k := range ex.Keys {
					add(fmt.Sprintf(`Writes example "%s": the value holds a message that meets then and the invariant`, k))
				}
				add("Writes the default: with only the inputs of the default, the value equals the default")
				always("Writes within the invariant: the kit checks every message the instance writes")
			case msg.DirIn:
				add("Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail")
				for _, k := range ex.Keys {
					add(fmt.Sprintf(`Reads example "%s" (MSG1 `+"`Expects`)", k))
				}
				add("Refuses a newer major version: the example message with v: 2; a refusal with Q5")
			}
		}
	}
	var out []Case
	for _, inst := range s.Wiring.Instances() {
		ns := make([]string, 0, len(per[inst]))
		for n := range per[inst] {
			ns = append(ns, n)
		}
		sort.Strings(ns)
		for _, n := range ns {
			k := 0
			for _, c := range per[inst][n] {
				if !c.Always {
					k++
					c.ID = fmt.Sprintf("CT.%s.%s.%d", inst, n, k)
				}
				out = append(out, c)
			}
		}
	}
	return out
}

// Relies gives one failing case per field that a reader port relies on and no example of its value carries
// (Q11.c, kern's "unmet").
func Relies(s Source) []Case {
	var out []Case
	for _, inst := range s.Wiring.Instances() {
		var refs []msg.PortRef
		for _, n := range sortedNames(s) {
			for _, p := range s.Wiring.Followers(n) {
				if p.Instance == inst && !containsRef(refs, p) {
					refs = append(refs, p)
				}
			}
		}
		sort.Slice(refs, func(i, j int) bool { return refs[i].Port < refs[j].Port })
		for _, p := range refs {
			port, _ := s.Wiring.Port(p)
			if port.Dir != msg.DirIn || len(port.Relies) == 0 {
				continue
			}
			for _, n := range s.Wiring.NamesOf(p) {
				have := map[string]bool{}
				for _, e := range s.Contracts[n].Examples.Vals {
					for _, f := range e.Fields {
						have[f] = true
					}
				}
				for _, f := range port.Relies {
					if have[f] {
						continue
					}
					out = append(out, Case{ID: fmt.Sprintf("CT.relies.%s.%s.%s", inst, p.Port, f), Instance: inst, Name: n,
						Dir: msg.DirIn, Text: fmt.Sprintf("Relies on field %s of %s", f, n),
						Unmet: fmt.Sprintf("unmet: %s relies on %s of %s, which no example carries", p, f, n)})
				}
			}
		}
	}
	return out
}

func sortedNames(s Source) []string {
	out := make([]string, 0, len(s.Contracts))
	for n := range s.Contracts {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func containsRef(rs []msg.PortRef, p msg.PortRef) bool {
	for _, r := range rs {
		if r == p {
			return true
		}
	}
	return false
}

// Markdown gives the cases as contracts63.py lists them in contracts.md, section "Contract tests per instance".
func Markdown(s Source, cs []Case) string {
	by := map[string][]Case{}
	for _, c := range cs {
		by[c.Instance] = append(by[c.Instance], c)
	}
	md := []string{"## Contract tests per instance", ""}
	for _, inst := range s.Wiring.Instances() {
		k := 0
		for _, c := range by[inst] {
			if !c.Always {
				k++
			}
		}
		md = append(md, fmt.Sprintf("### %s (%s): %d tests", inst, s.Instances[inst].Element, k), "")
		last := ""
		for _, c := range by[inst] {
			if c.Name != last {
				md = append(md, "- `"+c.Name+"`")
				last = c.Name
			}
			md = append(md, "  - "+c.Text)
		}
		md = append(md, "")
	}
	return strings.Join(md, "\n")
}

// Table gives the table of the cases (the always-on checks are no cases), merged with the table as it is (nil:
// none) by AT1.2's rules: a written case whose text is the same is kept; every other case is pending.
func Table(cs []Case, old []byte) ([]byte, error) {
	var lines []casegen.Line
	for _, c := range cs {
		if c.Always || c.ID == "" {
			continue
		}
		lines = append(lines, casegen.Line{ID: c.ID, Table: "contracts", Source: ContractsSource,
			Text: c.Instance + " " + c.Name + ": " + c.Text, Serves: []string{"Q11.b"}})
	}
	b, _, err := casegen.Merge(lines, old)
	return b, err
}
