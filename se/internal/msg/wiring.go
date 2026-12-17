package msg

// The wiring loader (MSG1 D1). Each instance names its ports locally in ports.yaml; wiring.yaml binds each port to
// standard names of contracts.json. The start refuses bad wiring: an unbound port, a type mismatch, two writers or
// two responders on one name. The checks are those of ch6/i2/contracts63.py; the shape, every fault at once, is
// quackitect's (src/q/wiring.go).

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// FaultKind is the kind of a fault of the wiring. A test checks the kind, not the words.
type FaultKind string

const (
	Unbound    FaultKind = "unbound port"
	Mismatch   FaultKind = "type mismatch"
	NotOneLead FaultKind = "not one writer or responder"
	NoSuch     FaultKind = "no such port, name or instance"
	BadPort    FaultKind = "bad port"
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

// Name is a standard name of contracts.json. A value carries Type; a request asks Type and answers Answers.
type Name struct {
	Kind    string
	Type    string
	Answers string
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
	if n, ok := ns[name]; ok {
		return n, true
	}
	if f := Family(name); f != "" {
		n, ok := ns[f]
		return n, ok
	}
	return Name{}, false
}

// PortRef names a port: `<instance>.<port>`.
type PortRef struct{ Instance, Port string }

func (p PortRef) String() string { return p.Instance + "." + p.Port }

// Port is a port of ports.yaml. Type is the type an out or in port carries, or the type a request asks; Answers is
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

// Instances gives the loaded instances in the order of wiring.yaml.
func (w *Wiring) Instances() []string { return append([]string(nil), w.instances...) }

// Port gives a port of a loaded instance.
func (w *Wiring) Port(p PortRef) (Port, bool) { x, ok := w.ports[p]; return x, ok }

// NamesOf gives the names a port is bound to: one for a writer, a responder or a caller; one or more for a reader.
func (w *Wiring) NamesOf(p PortRef) []string { return append([]string(nil), w.names[p]...) }

// Lead gives the one writer of a value or the one responder of a request.
func (w *Wiring) Lead(name string) (PortRef, bool) { p, ok := w.lead[name]; return p, ok }

// Readers gives the readers of a value, in the order of wiring.yaml: those of the name, then those of its family,
// which read each member (MOD1 D13). For a request it gives its callers.
func (w *Wiring) Readers(name string) []PortRef {
	out := w.Followers(name)
	if f := Family(name); f != "" {
		out = append(out, w.followers[f]...)
	}
	return out
}

// Members gives the members of family that have a writer, sorted (MOD1 D13). A reader of the family gets them.
func (w *Wiring) Members(family string) []string {
	var out []string
	for n := range w.lead {
		if Family(n) == family {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// Followers gives the readers of a value or the callers of a request, in the order of wiring.yaml.
func (w *Wiring) Followers(name string) []PortRef {
	return append([]PortRef(nil), w.followers[name]...)
}

// LoadWiring binds the ports of ports.yaml to the names by wiring.yaml. It loads only the instances that
// wiring.yaml lists. On any fault it gives a *WiringRefused with every fault and no wiring.
func LoadWiring(portsYAML, wiringYAML []byte, names Names) (*Wiring, error) {
	var faults []Fault
	fault := func(k FaultKind, at, cause, want, remedy string) {
		faults = append(faults, Fault{Kind: k, At: at, Refusal: Refusal{Cause: cause, Expectation: want, Remedy: remedy}})
	}

	var portsDoc map[string]struct {
		Ports map[string]yaml.Node `yaml:"ports"`
	}
	if err := yaml.Unmarshal(portsYAML, &portsDoc); err != nil {
		return nil, fmt.Errorf("ports.yaml: %w", err)
	}
	var wiringDoc struct {
		Instances []string  `yaml:"instances"`
		Wires     yaml.Node `yaml:"wires"`
	}
	if err := yaml.Unmarshal(wiringYAML, &wiringDoc); err != nil {
		return nil, fmt.Errorf("wiring.yaml: %w", err)
	}

	w := &Wiring{ports: map[PortRef]Port{}, names: map[PortRef][]string{}, lead: map[string]PortRef{},
		followers: map[string][]PortRef{}}

	// ports of the loaded instances
	loaded := map[string]bool{}
	for _, inst := range wiringDoc.Instances {
		if loaded[inst] {
			fault(NoSuch, inst, "the instance is listed twice", "each instance once in wiring.yaml", "remove the second entry")
			continue
		}
		loaded[inst] = true
		w.instances = append(w.instances, inst)
		d, ok := portsDoc[inst]
		if !ok || inst == "outside" {
			fault(NoSuch, inst, "the instance has no ports", "an instance of wiring.yaml is an instance of ports.yaml",
				"add its ports to ports.yaml or remove it from the instances")
			continue
		}
		for _, port := range sortedKeys(d.Ports) {
			node := d.Ports[port]
			ref := PortRef{inst, port}
			p, cause := parsePort(&node)
			if cause != "" {
				fault(BadPort, ref.String(), cause, "\"out <type>\", \"in <type>\", \"answer <asks> <answers>\" or \"call <asks> <answers>\", with types of msg",
					"correct the port in ports.yaml")
				continue
			}
			w.ports[ref] = p
		}
	}

	// wires, in the order of the file
	bound := map[PortRef]bool{}
	if wiringDoc.Wires.Kind != yaml.MappingNode && wiringDoc.Wires.Kind != 0 {
		return nil, fmt.Errorf("wiring.yaml: wires is not a mapping")
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(wiringDoc.Wires.Content); i += 2 {
		key, val := wiringDoc.Wires.Content[i].Value, wiringDoc.Wires.Content[i+1]
		if seen[key] {
			return nil, fmt.Errorf("wiring.yaml line %d: the wire %s is bound twice", wiringDoc.Wires.Content[i].Line, key)
		}
		seen[key] = true
		inst, port, _ := strings.Cut(key, ".")
		ref := PortRef{inst, port}
		p, ok := w.ports[ref]
		if !ok {
			cause := "no such port"
			if !loaded[inst] {
				cause = "the instance " + inst + " is not loaded"
			}
			fault(NoSuch, key, cause, "a wire binds a port of a loaded instance", "correct or remove the wire in wiring.yaml")
			continue
		}
		bound[ref] = true
		var targets []string
		list := val.Kind == yaml.SequenceNode
		if err := val.Decode(&targets); err != nil {
			var one string
			if err := val.Decode(&one); err != nil {
				fault(NoSuch, key, "the wire names no name", "a name or a list of names", "correct the wire in wiring.yaml")
				continue
			}
			targets = []string{one}
		}
		if list && p.Dir == DirOut {
			fault(Mismatch, key, "an out port is bound to a list", "an out port writes one name", "bind it to one name")
		}
		for _, n := range targets {
			if checkWire(key, n, p, names, fault) {
				w.names[ref] = append(w.names[ref], n)
				if p.Dir == DirOut || p.Dir == DirAnswer {
					if prev, twice := w.lead[n]; twice {
						what := map[Dir]string{DirOut: "writers", DirAnswer: "responders"}[p.Dir]
						fault(NotOneLead, n, fmt.Sprintf("two %s: %s and %s", what, prev, ref),
							"a value has one writer; a request has one responder", "bind only one of them to "+n)
						continue
					}
					w.lead[n] = ref
				} else {
					w.followers[n] = append(w.followers[n], ref)
				}
			}
		}
	}

	// unbound ports
	var unbound []PortRef
	for ref := range w.ports {
		if !bound[ref] {
			unbound = append(unbound, ref)
		}
	}
	sort.Slice(unbound, func(i, j int) bool { return unbound[i].String() < unbound[j].String() })
	for _, ref := range unbound {
		fault(Unbound, ref.String(), "the port is not bound", "every port of a loaded instance has a wire",
			"bind it in wiring.yaml, or remove the port")
	}

	// a reader or a caller with no writer or responder
	var lone []string
	for n := range w.followers {
		if _, ok := w.lead[n]; !ok && !IsFamily(n) { // a family's writers are its members: none is no fault
			lone = append(lone, n)
		}
	}
	sort.Strings(lone)
	for _, n := range lone {
		what := map[string]string{KindValue: "writer", KindRequest: "responder"}[names[n].Kind]
		fault(NotOneLead, n, fmt.Sprintf("no %s; %s need it", what, refs(w.followers[n])),
			"a value has one writer; a request has one responder",
			"load the instance that "+map[string]string{KindValue: "writes", KindRequest: "answers"}[names[n].Kind]+" "+n+", or unbind its readers")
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
		fault(NoSuch, key, "no such name "+n, "a standard name of contracts.json", "correct the name in wiring.yaml")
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
			"the port's type equals the name's type", "correct the port in ports.yaml or the wire in wiring.yaml")
	}
	if spec.Kind == KindRequest && p.Answers != spec.Answers {
		fault(Mismatch, key, fmt.Sprintf("the port answers %s; %s answers %s", p.Answers, n, spec.Answers),
			"the port's answer type equals the name's answer type", "correct the port in ports.yaml or the wire in wiring.yaml")
	}
	return true
}

// parsePort reads a port spec: a string, or a mapping {port: <spec>, relies: [fields]}. It gives a cause on a fault.
func parsePort(node *yaml.Node) (Port, string) {
	var spec string
	var relies []string
	if node.Kind == yaml.MappingNode {
		var m struct {
			Port   string   `yaml:"port"`
			Relies []string `yaml:"relies"`
		}
		if err := node.Decode(&m); err != nil {
			return Port{}, "the port is not a spec: " + err.Error()
		}
		spec, relies = m.Port, m.Relies
	} else if err := node.Decode(&spec); err != nil {
		return Port{}, "the port is not a spec: " + err.Error()
	}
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

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func refs(rs []PortRef) string {
	s := make([]string, len(rs))
	for i, r := range rs {
		s[i] = r.String()
	}
	return strings.Join(s, ", ")
}
