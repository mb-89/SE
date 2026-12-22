package resolve

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se"
	"se/internal/api"
	"se/internal/msg"
)

// The IDs of the resolver's refusals and findings (ER1, MOD1 D6, D9). A search of the code for one finds its rule.
const (
	IDWriterTwo    = "resolve.writer.two"    // two modules write one name, or answer one request
	IDLinkUnknown  = "resolve.link.unknown"  // a connect: names a module or a port that is not there
	IDLinkDirect   = "resolve.link.direct"   // info: a port is linked to another module's port, not to a name
	IDNameMissing  = "resolve.name.missing"  // a needed name has no writer or responder among the candidates
	IDTypeMismatch = "resolve.type.mismatch" // a port's type is not its name's type
	IDNameUnknown  = "resolve.name.unknown"  // a port names no name of the catalog
	IDPortBad      = "resolve.port.bad"      // a port's spec is broken, or it names no name
	IDProject      = "resolve.project"       // se.yaml does not read
)

// Self is the entry of se.yaml that holds the config and the port changes of SE's modules (MOD1.2 P1). It is no module.
const Self = "se"

// linkForm is a direct link, <module>.<port>; a standard name has a slash instead.
var linkForm = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z][a-z0-9-]*$`)

// Plan is the result of a check that passed: the wiring, the modules it loads, and the info findings.
type Plan struct {
	Wiring  *msg.Wiring
	Modules []*Manifest
	Info    []*msg.Refusal // resolve.link.direct, one per direct link
}

// Project is what the resolver reads of a project: its component list and its port changes (MOD1.2 P2).
type Project struct {
	Connect    map[string]string // <module>.<port> -> a standard name or a link <module>.<port>
	Components []string          // the component list, sorted: the default entries and those of se.yaml (MOD1.11)
	Sourced    []string          // the components of se.yaml that name their own source: template modules (SET1.3)
}

// Defaults gives the default entries of the component list: SE's own modules (se/components.yaml).
func Defaults() []string {
	p, err := readComponents(se.Components())
	if err != nil {
		panic("se/components.yaml does not read: " + err.Error()) // a broken build: a test reads it
	}
	return p.Components
}

// ReadProject reads se.yaml: its components beside the default ones, and components.se.connect. An empty file is a
// project with the default entries.
func ReadProject(data []byte) (Project, error) {
	p, err := readComponents(data)
	if err != nil {
		return Project{}, err
	}
	p.Components = append(p.Components, Defaults()...)
	slices.Sort(p.Components)
	p.Components = slices.Compact(p.Components)
	return p, nil
}

// readComponents reads the components: of one file.
func readComponents(data []byte) (Project, error) {
	var doc struct {
		Components map[string]struct {
			Connect map[string]string `yaml:"connect"`
			Remote  string            `yaml:"remote"`
			Path    string            `yaml:"path"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Project{}, &msg.Refusal{ID: IDProject, Cause: "se.yaml does not read: " + api.YAMLCause(err),
			Expectation: "se.yaml is YAML; components.se.connect maps <module>.<port> to a name or a link",
			Remedy:      "correct se.yaml"}
	}
	p := Project{Connect: doc.Components[Self].Connect}
	for c, e := range doc.Components {
		if c != Self {
			p.Components = append(p.Components, c)
		}
		if e.Remote != "" || e.Path != "" {
			p.Sourced = append(p.Sourced, c)
		}
	}
	slices.Sort(p.Components)
	slices.Sort(p.Sourced)
	return p, nil
}

// Check builds the wiring of the modules for the project, by the names of the catalog. It is pure: it gives a plan,
// or every error and no plan (MOD1 D10). The candidates are the hub's own parts (Core) and the modules that the
// project's component list names, each with ports (MOD1.11). There is no other way in.
func Check(p Project, names msg.Names, modules []*Manifest) (*Plan, []*msg.Refusal) {
	var errs, info []*msg.Refusal
	byName := map[string]*Manifest{}
	var cands []*Manifest
	listed, bad := named(p, modules)
	errs = append(errs, bad...)
	for _, m := range modules {
		if !m.core && !slices.Contains(listed, m) {
			continue
		}
		if len(m.Ports) > 0 {
			byName[m.Element] = m
			cands = append(cands, m)
		}
	}
	port := func(ref string) (*Manifest, Port, bool) {
		mod, local, _ := strings.Cut(ref, ".")
		m, ok := byName[mod]
		if !ok {
			return nil, Port{}, false
		}
		pt, ok := m.Ports[local]
		return m, pt, ok
	}
	for _, key := range slices.Sorted(maps.Keys(p.Connect)) {
		if _, _, ok := port(key); !ok {
			errs = append(errs, &msg.Refusal{ID: IDLinkUnknown,
				Cause:       fmt.Sprintf("se.yaml connects %s, but no candidate module has that port", key),
				Expectation: "components.se.connect names <module>.<port> of a module of the project",
				Remedy:      "correct the key, or add the module to components"})
		}
	}
	var decls []msg.Decl
	for _, m := range cands {
		d := msg.Decl{Instance: m.Element}
		for _, local := range slices.Sorted(maps.Keys(m.Ports)) {
			pt := m.Ports[local]
			key := m.Element + "." + local
			ns := []string(pt.Name)
			if to, ok := p.Connect[key]; ok {
				ns = []string{to}
				if linkForm.MatchString(to) {
					_, target, ok := port(to)
					if !ok {
						errs = append(errs, &msg.Refusal{ID: IDLinkUnknown,
							Cause:       fmt.Sprintf("se.yaml links %s to %s, but no candidate module has that port", key, to),
							Expectation: "a link names <module>.<port> of a module of the project",
							Remedy:      "correct the link, or add the module to components"})
						continue
					}
					ns = target.Name
					info = append(info, &msg.Refusal{ID: IDLinkDirect,
						Cause:       fmt.Sprintf("se.yaml links %s directly to %s (%s)", key, to, strings.Join(ns, ", ")),
						Expectation: "a port names a standard name; a link skips the catalog's meaning",
						Remedy:      "prefer a standard name in connect:"})
				}
			}
			d.Ports = append(d.Ports, msg.PortDecl{Name: local, Spec: pt.Port, Relies: pt.Relies, Names: ns,
				Optional: pt.Optional})
		}
		decls = append(decls, d)
	}
	w, err := msg.BuildWiring(decls, names)
	if r, ok := err.(*msg.WiringRefused); ok {
		for _, f := range r.Faults {
			errs = append(errs, fault(f))
		}
	} else if err != nil {
		errs = append(errs, &msg.Refusal{ID: IDPortBad, Cause: err.Error(), Expectation: "a wiring", Remedy: "correct the modules"})
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return &Plan{Wiring: w, Modules: cands, Info: info}, nil
}

// fault gives the refusal of one fault of the wiring, with the resolver's ID.
func fault(f msg.Fault) *msg.Refusal {
	r := f.Refusal
	r.Cause = f.At + ": " + r.Cause
	switch {
	case f.Kind == msg.NotOneLead && strings.HasPrefix(f.Refusal.Cause, "two "):
		r.ID = IDWriterTwo
	case f.Kind == msg.NotOneLead:
		r.ID = IDNameMissing
	case f.Kind == msg.Mismatch:
		r.ID = IDTypeMismatch
	case f.Kind == msg.NoSuch:
		r.ID = IDNameUnknown
	default:
		r.ID = IDPortBad
	}
	return &r
}

// Reload checks the project again (MOD1 D11). On success it gives the new plan; on errors it gives the old plan
// and the errors, so the running system stays.
func Reload(old *Plan, p Project, names msg.Names, modules []*Manifest) (*Plan, []*msg.Refusal) {
	plan, errs := Check(p, names, modules)
	if len(errs) > 0 {
		return old, errs
	}
	return plan, nil
}

// Refused is the refusal of a start: every error of the check at once (MOD1 D10).
type Refused struct{ Errors []*msg.Refusal }

func (r *Refused) Error() string {
	n := fmt.Sprintf("%d errors", len(r.Errors))
	if len(r.Errors) == 1 {
		n = "1 error"
	}
	lines := []string{"the project's wiring is refused with " + n + "; nothing loads:"}
	for i, e := range r.Errors { // a command shows the first line only, so the first error is on it
		if i == 0 {
			lines[0] += " " + e.Error()
			continue
		}
		lines = append(lines, "- "+e.ID+": "+e.Error())
	}
	return strings.Join(lines, "\n")
}
