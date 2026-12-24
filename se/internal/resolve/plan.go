package resolve

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
	"se/internal/errid"
	"se/internal/msg"
)

// Self is the component every project has: SE itself. Its modules are the built-in ones (MOD1.2 P1).
const Self = "se"

// linkForm is a direct link, <module>.<port>; a standard name has a slash instead.
var linkForm = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z][a-z0-9-]*$`)

// Plan is the result of a check that passed: the wiring, the modules it loads, and the info findings.
type Plan struct {
	Wiring  *msg.Wiring
	Modules []*Manifest
	Info    []*msg.Refusal // resolve.link.direct, one per direct link
}

// Project is the part of se.yaml the resolver reads: the port changes of the component se (MOD1.2 P2).
type Project struct {
	Connect map[string]string // <module>.<port> -> a standard name or a link <module>.<port>
}

// ReadProject reads se.yaml: components.se.connect. An empty file is an empty project.
func ReadProject(data []byte) (Project, error) {
	var doc struct {
		Components map[string]struct {
			Connect map[string]string `yaml:"connect"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Project{}, msg.Refuse(errid.ResolveProject, "se.yaml does not read: "+phrase.YAMLCause(err),
			"se.yaml is YAML; components.se.connect maps <module>.<port> to a name or a link",
			"correct se.yaml")
	}
	return Project{Connect: doc.Components[Self].Connect}, nil
}

// Check builds the wiring of the modules for the project, by the names of the catalog. It is pure: it gives a plan,
// or every error and no plan (MOD1 D10). Each module with ports is a candidate (MOD1.2 P1).
func Check(p Project, names msg.Names, modules []*Manifest) (*Plan, []*msg.Refusal) {
	var errs, info []*msg.Refusal
	byName := map[string]*Manifest{}
	byShort := map[string]*Manifest{}
	var cands []*Manifest
	for _, m := range modules {
		if first, ok := byShort[m.Short]; ok && m.Short != "" {
			errs = append(errs, msg.Refuse(errid.ResolveDeclaredTwice,
				fmt.Sprintf("the modules %s and %s both have the short name %s", first.Element, m.Element, m.Short),
				"no two modules have one short name, for it starts the ID of all that a module registers",
				"give one of the two another short: in its module.yaml"))
		}
		byShort[m.Short] = m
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
			errs = append(errs, msg.Refuse(errid.ResolveLinkUnknown,
				fmt.Sprintf("se.yaml connects %s, but no candidate module has that port", key),
				"components.se.connect names <module>.<port> of a module of the project",
				"correct the key, or add the module to components"))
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
						errs = append(errs, msg.Refuse(errid.ResolveLinkUnknown,
							fmt.Sprintf("se.yaml links %s to %s, but no candidate module has that port", key, to),
							"a link names <module>.<port> of a module of the project",
							"correct the link, or add the module to components"))
						continue
					}
					ns = target.Name
					info = append(info, msg.Refuse(errid.ResolveLinkDirect,
						fmt.Sprintf("se.yaml links %s directly to %s (%s)", key, to, strings.Join(ns, ", ")),
						"a port names a standard name; a link skips the catalog's meaning",
						"prefer a standard name in connect:"))
				}
			}
			d.Ports = append(d.Ports, msg.PortDecl{Name: local, Spec: pt.Port, Relies: pt.Relies, Names: ns,
				Optional: pt.Optional})
		}
		d.Ports = append(d.Ports, shown(m, d, modules, names)...)
		decls = append(decls, d)
	}
	w, err := msg.BuildWiring(decls, names)
	if r, ok := err.(*msg.WiringRefused); ok {
		for _, f := range r.Faults {
			errs = append(errs, fault(f))
		}
	} else if err != nil {
		errs = append(errs, msg.Refuse(errid.ResolvePortBad, err.Error(), "a wiring", "correct the modules"))
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return &Plan{Wiring: w, Modules: cands, Info: info}, nil
}

// shown gives the ports by which the module m, declared as d, asks the requests of the commands that it shows
// (Manifest.Shows), without those that it has a port for. So a new command needs no change of the modules that show it.
func shown(m *Manifest, d msg.Decl, modules []*Manifest, names msg.Names) []msg.PortDecl {
	var out []msg.PortDecl
	has := func(ps []msg.PortDecl, request string) bool {
		return slices.ContainsFunc(ps, func(p msg.PortDecl) bool { return slices.Contains(p.Names, request) })
	}
	for _, x := range modules {
		for _, c := range x.Commands {
			n, ok := names[c.Request]
			if !ok || n.Kind != msg.KindRequest || !slices.ContainsFunc(m.Shows, func(place string) bool { _, in := c.Places[place]; return in }) ||
				has(d.Ports, c.Request) || has(out, c.Request) {
				continue
			}
			out = append(out, msg.PortDecl{Name: "command-" + strings.ReplaceAll(c.Request, "/", "-"),
				Spec: string(msg.DirCall) + " " + n.Type + " " + n.Answers, Names: []string{c.Request}, Optional: true})
		}
	}
	return out
}

// fault gives the refusal of one fault of the wiring, with the resolver's ID.
func fault(f msg.Fault) *msg.Refusal {
	r := f.Refusal
	r.Cause = f.At + ": " + r.Cause
	switch {
	case f.Kind == msg.TwoLeads:
		r.ID = errid.ResolveWriterTwo
	case f.Kind == msg.NoLead:
		r.ID = errid.ResolveNameMissing
	case f.Kind == msg.Mismatch:
		r.ID = errid.ResolveTypeMismatch
	case f.Kind == msg.NoSuch:
		r.ID = errid.ResolveNameUnknown
	default:
		r.ID = errid.ResolvePortBad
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

// BuiltinPlan gives the plan of the built-in modules (se.Modules) for an empty project.
func BuiltinPlan(names msg.Names) (*Plan, []*msg.Refusal) {
	fsys, root := Builtin()
	ms, err := Load(fsys, root)
	if err != nil {
		return nil, []*msg.Refusal{msg.Refuse(errid.ResolvePortBad, err.Error(), "the built-in modules load",
			"correct the module.yaml the cause names")}
	}
	return Check(Project{}, names, ms)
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
		lines = append(lines, "- "+errid.Text(e.ID)+": "+e.Error())
	}
	return strings.Join(lines, "\n")
}
