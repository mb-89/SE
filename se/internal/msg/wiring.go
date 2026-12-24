package msg

// The wiring (MSG1 D1, MOD1.2). Each module names its ports locally in its module.yaml, each with its standard
// names of the catalog; the resolver (se/internal/resolve) builds the declarations. The start refuses bad wiring: a
// port with no name, a type mismatch, two writers or two responders on one name, a needed name with none. The shape, every fault at once, is
// quackitect's (src/q/wiring.go).

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"se/internal/errid"
)

// FaultKind is the kind of a fault of the wiring. A test checks the kind, not the words.
type FaultKind string

const (
	Unbound  FaultKind = "unbound port"
	Mismatch FaultKind = "type mismatch"
	TwoLeads FaultKind = "two writers or responders"
	NoLead   FaultKind = "no writer or responder"
	NoSuch   FaultKind = "no such port, name or instance"
	BadPort  FaultKind = "bad port"
)

// Dir is the direction of a port: a value is written (out) and read (in); a request is answered and called.
type Dir string

const (
	DirOut    Dir = "out"
	DirIn     Dir = "in"
	DirAnswer Dir = "answer"
	DirCall   Dir = "call"
)

// Kinds of a standard name.
const (
	KindValue   = "value"
	KindRequest = "request"
)

// Fault is one fault of the wiring: its kind, its place (`<instance>.<port>`, an instance or a name), and cause,
// expectation and remedy (Q5).
type Fault struct {
	Kind FaultKind
	At   string
	Refusal
}

func (f Fault) String() string { return f.At + ": " + f.Refusal.Error() }

// WiringRefused is the refusal of the start: every fault of the wiring at once.
type WiringRefused struct{ Faults []Fault }

func (r *WiringRefused) Error() string {
	lines := []string{fmt.Sprintf("the wiring is refused with %d faults:", len(r.Faults))}
	for _, f := range r.Faults {
		lines = append(lines, "- "+f.String())
	}
	return strings.Join(lines, "\n")
}

// Name is a standard name of the catalog. A value carries Type; a request asks Type and answers Answers.
type Name struct {
	Kind    string
	Type    string
	Answers string
	Each    bool          // a request: each ask runs beside the others, and holds none of them
	Wait    time.Duration // how long a caller waits for the answer of a request; 0: the hub's wait
	// Stuck is how much longer than Wait the responder of a request may take before it counts as stuck; 0: the hub's
	// rule.
	Stuck time.Duration
	// Group is the field that groups the members of a set, and Count the field whose values are counted: the hub
	// keeps such a set as one entry per group and its counts. "" for any other value.
	Group, Count string
	// Event says that each write is news: an equal write is published too.
	Event bool
}

// Names are the standard names by name.
type Names map[string]Name

// memberForm is the last part of a member of a family: one word.
var memberForm = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Family gives the family of name, "<first part>/*", when name is a member of a family: its last part is one word
// and not "*" (MOD1 D13). It gives "" for a name of no family form.
func Family(name string) string {
	first, last, ok := strings.Cut(name, "/")
	if !ok || !memberForm.MatchString(last) {
		return ""
	}
	return first + "/*"
}

// IsFamily says whether name is a family, "<first part>/*".
func IsFamily(name string) bool { return strings.HasSuffix(name, "/*") }

// Of gives the standard name of name: the name itself, or the family it is a member of (MOD1 D13).
func (ns Names) Of(name string) (Name, bool) {
	n, ok := ns[name]
	if !ok {
		n, ok = ns[Family(name)]
	}
	return n, ok
}

// PortRef names a port: `<instance>.<port>`.
type PortRef struct{ Instance, Port string }

func (p PortRef) String() string { return p.Instance + "." + p.Port }

// Port is a port of a module (module.yaml). Type is the type an out or in port carries, or the type a request asks; Answers is
// the type a request answers. Relies are the fields of the value a reader relies on.
type Port struct {
	Dir     Dir
	Type    string
	Answers string
	Relies  []string
}

// Wiring is a loaded wiring with no fault.
type Wiring struct {
	instances []string
	ports     map[PortRef]Port
	names     map[PortRef][]string
	lead      map[string]PortRef
	followers map[string][]PortRef
}

// Instances gives the loaded instances in the order of their declarations.
func (w *Wiring) Instances() []string { return append([]string(nil), w.instances...) }

// Ports gives every port of the loaded instances, sorted.
func (w *Wiring) Ports() []PortRef {
	return slices.SortedFunc(maps.Keys(w.ports), func(a, b PortRef) int { return strings.Compare(a.String(), b.String()) })
}

// Port gives a port of a loaded instance.
func (w *Wiring) Port(p PortRef) (Port, bool) { x, ok := w.ports[p]; return x, ok }

// NamesOf gives the names a port is bound to: one for a writer, a responder or a caller; one or more for a reader.
func (w *Wiring) NamesOf(p PortRef) []string { return append([]string(nil), w.names[p]...) }

// Lead gives the one writer of a value or the one responder of a request.
func (w *Wiring) Lead(name string) (PortRef, bool) { p, ok := w.lead[name]; return p, ok }

// Readers gives the readers of a value, in the order of the declarations: those of the name, then those of its family,
// which read each member (MOD1 D13). For a request it gives its callers.
func (w *Wiring) Readers(name string) []PortRef {
	return append(w.Followers(name), w.followers[Family(name)]...)
}

// Members gives the members of family that have a writer, sorted (MOD1 D13). A reader of the family gets them.
func (w *Wiring) Members(family string) []string {
	var out []string
	for n := range w.lead {
		if Family(n) == family {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// Followers gives the readers of a value or the callers of a request, in the order of the declarations.
func (w *Wiring) Followers(name string) []PortRef {
	return append([]PortRef(nil), w.followers[name]...)
}

// Decl declares an instance: its ports, each with the standard names it binds (MOD1.2). The resolver builds the
// declarations from the modules' module.yaml and se.yaml.
type Decl struct {
	Instance string
	Ports    []PortDecl
}

// PortDecl declares one port: its local name, its spec ("out <type>", "in <type>", "answer <asks> <answers>",
// "call <asks> <answers>"), the fields a reader relies on, its names and whether it may have no writer.
type PortDecl struct {
	Name     string
	Spec     string
	Relies   []string
	Names    []string
	Optional bool
}

// BuildWiring binds the declared ports to the names. On any fault it gives a *WiringRefused with every fault and
// no wiring.
func BuildWiring(decls []Decl, names Names) (*Wiring, error) {
	var faults []Fault
	fault := func(k FaultKind, at, cause, want, remedy string) {
		faults = append(faults, Fault{Kind: k, At: at, Refusal: *Refuse(errid.ResolvePortBad, cause, want, remedy)})
	}
	w := &Wiring{ports: map[PortRef]Port{}, names: map[PortRef][]string{}, lead: map[string]PortRef{},
		followers: map[string][]PortRef{}}
	needed := map[string][]PortRef{} // the followers of a name that are not optional
	for _, d := range decls {
		if slices.Contains(w.instances, d.Instance) {
			fault(NoSuch, d.Instance, "the instance is declared twice", "each module once", "remove the second module")
			continue
		}
		w.instances = append(w.instances, d.Instance)
		for _, pd := range d.Ports {
			ref := PortRef{d.Instance, pd.Name}
			key := ref.String()
			p, cause := ParsePort(pd.Spec, pd.Relies)
			if cause != "" {
				fault(BadPort, key, cause, "\"out <type>\", \"in <type>\", \"answer <asks> <answers>\" or \"call <asks> <answers>\", with types of msg",
					"correct the port in the module's module.yaml")
				continue
			}
			w.ports[ref] = p
			if len(pd.Names) == 0 {
				fault(Unbound, key, "the port names no standard name", "every port names its standard name",
					"give the port a name in its module.yaml")
				continue
			}
			if len(pd.Names) > 1 && p.Dir != DirIn {
				fault(Mismatch, key, "a "+string(p.Dir)+" port names more than one name", "only a reader reads more than one name", "give it one name")
			}
			for _, n := range pd.Names {
				if !checkWire(key, n, p, names, fault) {
					continue
				}
				w.names[ref] = append(w.names[ref], n)
				if p.Dir == DirOut || p.Dir == DirAnswer {
					if prev, twice := w.lead[n]; twice {
						what := map[Dir]string{DirOut: "writers", DirAnswer: "responders"}[p.Dir]
						fault(TwoLeads, n, fmt.Sprintf("two %s: %s and %s", what, prev, ref),
							"a value has one writer; a request has one responder", "remove one module from components, or move one port with connect:")
						continue
					}
					w.lead[n] = ref
					continue
				}
				w.followers[n] = append(w.followers[n], ref)
				if !pd.Optional {
					needed[n] = append(needed[n], ref)
				}
			}
		}
	}
	// a needed name with no writer or responder: a follower that is not optional
	for _, n := range slices.Sorted(maps.Keys(needed)) {
		if _, ok := w.lead[n]; ok || IsFamily(n) { // a family's writers are its members: none is no fault
			continue
		}
		what, does := "writer", "writes"
		if spec, _ := names.Of(n); spec.Kind == KindRequest {
			what, does = "responder", "answers"
		}
		var need []string
		for _, r := range needed[n] {
			need = append(need, r.String())
		}
		fault(NoLead, n, fmt.Sprintf("no %s; %s need it", what, strings.Join(need, ", ")), "a value has one writer; a request has one responder",
			"add the module that "+does+" "+n+" to components, or make the ports optional")
	}
	if len(faults) > 0 {
		return nil, &WiringRefused{Faults: faults}
	}
	return w, nil
}

// checkWire checks one binding of a port to a name and reports each fault. It says whether the binding stands: a
// type fault keeps it, so that one fault does not also report its name as having no writer.
func checkWire(key, n string, p Port, names Names, fault func(FaultKind, string, string, string, string)) bool {
	spec, ok := names.Of(n)
	if IsFamily(n) && p.Dir != DirIn {
		fault(Mismatch, key, "a "+string(p.Dir)+" port on the family "+n, "only a reader binds a family; a writer binds a member",
			"bind the port to one member of "+n)
		return false
	}
	if !ok {
		fault(NoSuch, key, "no such name "+n, "a standard name of the catalog", "correct the port's name in its module.yaml, or its connect: in se.yaml")
		return false
	}
	value := p.Dir == DirOut || p.Dir == DirIn
	if value != (spec.Kind == KindValue) {
		fault(Mismatch, key, fmt.Sprintf("a %s port on the %s %s", p.Dir, spec.Kind, n),
			"out and in ports on values; answer and call ports on requests", "bind the port to a name of its kind")
		return false
	}
	if p.Type != spec.Type {
		fault(Mismatch, key, fmt.Sprintf("the port carries %s; %s carries %s", p.Type, n, spec.Type),
			"the port's type equals the name's type", "correct the port in its module.yaml, or its connect: in se.yaml")
	}
	if spec.Kind == KindRequest && p.Answers != spec.Answers {
		fault(Mismatch, key, fmt.Sprintf("the port answers %s; %s answers %s", p.Answers, n, spec.Answers),
			"the port's answer type equals the name's answer type", "correct the port in its module.yaml, or its connect: in se.yaml")
	}
	return true
}

// ParsePort reads a port spec and the fields a reader relies on. It gives a cause on a fault.
func ParsePort(spec string, relies []string) (Port, string) {
	f := strings.Fields(spec)
	var p Port
	switch {
	case len(f) == 2 && (f[0] == "out" || f[0] == "in"):
		p = Port{Dir: Dir(f[0]), Type: f[1]}
	case len(f) == 3 && (f[0] == "answer" || f[0] == "call"):
		p = Port{Dir: Dir(f[0]), Type: f[1], Answers: f[2]}
	default:
		return Port{}, fmt.Sprintf("bad spec %q", spec)
	}
	if len(relies) > 0 && p.Dir != DirIn {
		return Port{}, "only a reader port names the fields it relies on"
	}
	p.Relies = relies
	for _, t := range []string{p.Type, p.Answers} {
		if t != "" && Version(t) == 0 {
			return Port{}, "no message type " + t
		}
	}
	return p, ""
}
