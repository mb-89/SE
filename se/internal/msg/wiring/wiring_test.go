package wiring

import (
	"errors"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// LoadWiring builds the wiring of the small layouts of these tests, written as the old ports.yaml and wiring.yaml:
// each wire becomes the names of its port's declaration. A wire of no declared port fails the test.
func LoadWiring(portsYAML, wiringYAML []byte, names Names) (*Wiring, error) {
	var ports map[string]struct {
		Ports map[string]yaml.Node `yaml:"ports"`
	}
	var wiring struct {
		Instances []string             `yaml:"instances"`
		Wires     map[string]yaml.Node `yaml:"wires"`
	}
	if err := yaml.Unmarshal(portsYAML, &ports); err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(wiringYAML, &wiring); err != nil {
		return nil, err
	}
	var decls []Decl
	for _, inst := range wiring.Instances {
		d := Decl{Instance: inst}
		for name, node := range ports[inst].Ports {
			pd := PortDecl{Name: name}
			if node.Kind == yaml.MappingNode {
				var m struct {
					Port   string   `yaml:"port"`
					Relies []string `yaml:"relies"`
				}
				if err := node.Decode(&m); err != nil {
					return nil, err
				}
				pd.Spec, pd.Relies = m.Port, m.Relies
			} else if err := node.Decode(&pd.Spec); err != nil {
				return nil, err
			}
			if w, ok := wiring.Wires[inst+"."+name]; ok {
				if w.Kind == yaml.SequenceNode {
					_ = w.Decode(&pd.Names)
				} else {
					var one string
					_ = w.Decode(&one)
					pd.Names = []string{one}
				}
			}
			d.Ports = append(d.Ports, pd)
		}
		decls = append(decls, d)
	}
	return BuildWiring(decls, names)
}

// The small layout of these tests: a writer of findings, two readers, a rule responder and a caller.
const (
	tinyPorts = `
outside:
  clock: {what: the clock}
sentinel:
  element: Checks
  ports:
    findings: out finding
    judge: call action verdict
pages:
  element: Pages
  ports:
    findings: {port: in finding, relies: [cause]}
work:
  element: Work queue
  ports:
    findings: in finding
process:
  element: Process steps
  ports:
    judge: answer action verdict
`
	tinyWiring = `
instances: [sentinel, pages, work, process]
wires:
  sentinel.findings: findings/sentinel
  pages.findings: findings/sentinel
  work.findings: [findings/sentinel]
  process.judge: sentinel/check
  sentinel.judge: sentinel/check
`
)

// tinyNameTable gives the names of the small layout.
func tinyNameTable(t *testing.T) Names {
	t.Helper()
	return Names{
		"findings/sentinel": {Kind: KindValue, Type: "finding"},
		"sentinel/check":    {Kind: KindRequest, Type: "action", Answers: "verdict"},
	}
}

// faults loads the layout and gives the faults it is refused with; it fails when the error is not a refusal.
func faults(t *testing.T, ports, wiring string) []Fault {
	t.Helper()
	w, err := LoadWiring([]byte(ports), []byte(wiring), tinyNameTable(t))
	if err == nil {
		if w == nil {
			t.Fatal("no wiring and no error")
		}
		return nil
	}
	var r *WiringRefused
	if !errors.As(err, &r) {
		t.Fatalf("error %v is not a *WiringRefused", err)
	}
	return r.Faults
}

// refusedWith fails unless the layout is refused with a fault of the kind at the place.
func refusedWith(t *testing.T, ports, wiring string, kind FaultKind, at string) {
	t.Helper()
	fs := faults(t, ports, wiring)
	for _, f := range fs {
		if f.Kind == kind && f.At == at {
			return
		}
	}
	t.Errorf("want a fault %q at %s, got %v", kind, at, fs)
}

func TestTinyWiringLoads(t *testing.T) {
	if fs := faults(t, tinyPorts, tinyWiring); len(fs) != 0 {
		t.Fatalf("the tiny layout is refused: %v", fs)
	}
}

// W2
func TestUnboundPortRefused(t *testing.T) {
	wiring := strings.Replace(tinyWiring, "  work.findings: [findings/sentinel]\n", "", 1)
	refusedWith(t, tinyPorts, wiring, Unbound, "work.findings")
}

// W3
func TestTypeMismatchRefused(t *testing.T) {
	t.Run("value type", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "    findings: in finding", "    findings: in item", 1)
		refusedWith(t, ports, tinyWiring, Mismatch, "work.findings")
	})
	t.Run("ask type", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "judge: call action verdict", "judge: call request verdict", 1)
		refusedWith(t, ports, tinyWiring, Mismatch, "sentinel.judge")
	})
	t.Run("answer type", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "judge: answer action verdict", "judge: answer action answer", 1)
		refusedWith(t, ports, tinyWiring, Mismatch, "process.judge")
	})
	t.Run("direction", func(t *testing.T) {
		wiring := strings.Replace(tinyWiring, "work.findings: [findings/sentinel]", "work.findings: sentinel/check", 1)
		refusedWith(t, tinyPorts, wiring, Mismatch, "work.findings")
	})
}

// W4
func TestTwoWritersRefused(t *testing.T) {
	t.Run("value", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "    findings: in finding", "    findings: out finding", 1)
		wiring := strings.Replace(tinyWiring, "work.findings: [findings/sentinel]", "work.findings: findings/sentinel", 1)
		refusedWith(t, ports, wiring, TwoLeads, "findings/sentinel")
	})
	t.Run("request", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "judge: call action verdict", "judge: answer action verdict", 1)
		refusedWith(t, ports, tinyWiring, TwoLeads, "sentinel/check")
	})
}

// W5: Q17.c, remove a component that another needs.
func TestRemovedComponentRefused(t *testing.T) {
	wiring := strings.Replace(tinyWiring, "[sentinel, pages, work, process]", "[pages, work, process]", 1)
	wiring = strings.Replace(wiring, "  sentinel.findings: findings/sentinel\n", "", 1)
	wiring = strings.Replace(wiring, "  sentinel.judge: sentinel/check\n", "", 1)
	refusedWith(t, tinyPorts, wiring, NoLead, "findings/sentinel")
	for _, f := range faults(t, tinyPorts, wiring) {
		if f.At == "sentinel/check" {
			t.Errorf("a request with a responder and no caller is refused: %v", f)
		}
	}
}

// W6. MOD1.2: a port is declared in its module, so a wire to no port or to a module that is not loaded cannot be
// written; a connect: to one is the resolver's resolve.link.unknown.
func TestUnknownPortNameOrType(t *testing.T) {
	t.Run("no such name", func(t *testing.T) {
		wiring := strings.Replace(tinyWiring, "pages.findings: findings/sentinel", "pages.findings: findings/chekcs", 1)
		refusedWith(t, tinyPorts, wiring, NoSuch, "pages.findings")
	})
	t.Run("type msg does not know", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "    findings: in finding", "    findings: in findng", 1)
		refusedWith(t, ports, tinyWiring, BadPort, "work.findings")
	})
	t.Run("bad spec", func(t *testing.T) {
		ports := strings.Replace(tinyPorts, "    findings: in finding", "    findings: read finding", 1)
		refusedWith(t, ports, tinyWiring, BadPort, "work.findings")
	})
}

// W7
func TestWireTwiceRefused(t *testing.T) {
	_, err := LoadWiring([]byte(tinyPorts), []byte(tinyWiring+"  pages.findings: findings/sentinel\n"), tinyNameTable(t))
	if err == nil || !strings.Contains(err.Error(), "pages.findings") {
		t.Fatalf("a wire bound twice is not refused by its key: %v", err)
	}
}

// W8
func TestAllFaultsAtOnce(t *testing.T) {
	ports := strings.Replace(tinyPorts, "judge: answer action verdict", "judge: answer action answer", 1)
	wiring := strings.Replace(tinyWiring, "  work.findings: [findings/sentinel]\n", "", 1)
	wiring = strings.Replace(wiring, "pages.findings: findings/sentinel", "pages.findings: findings/chekcs", 1)
	_, err := LoadWiring([]byte(ports), []byte(wiring), tinyNameTable(t))
	var r *WiringRefused
	if !errors.As(err, &r) {
		t.Fatalf("error %v is not a *WiringRefused", err)
	}
	if len(r.Faults) != 3 {
		t.Fatalf("%d faults, want 3: %v", len(r.Faults), r.Faults)
	}
	for _, f := range r.Faults {
		if f.Cause == "" || f.Expectation == "" || f.Remedy == "" || f.At == "" {
			t.Errorf("fault without place, cause, expectation or remedy: %+v", f)
		}
		if !strings.Contains(err.Error(), f.Cause) {
			t.Errorf("the error does not name the cause %q", f.Cause)
		}
	}
}

// W9
func TestOutPortWritesOneName(t *testing.T) {
	wiring := strings.Replace(tinyWiring, "sentinel.findings: findings/sentinel", "sentinel.findings: [findings/sentinel, findings/x]", 1)
	refusedWith(t, tinyPorts, wiring, Mismatch, "sentinel.findings")
}

// W10
func TestBindingLookup(t *testing.T) {
	w, err := LoadWiring([]byte(tinyPorts), []byte(tinyWiring), tinyNameTable(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := w.NamesOf(PortRef{"work", "findings"}); len(got) != 1 || got[0] != "findings/sentinel" {
		t.Errorf("work.findings is bound to %v", got)
	}
	if lead, ok := w.Lead("findings/sentinel"); !ok || lead != (PortRef{"sentinel", "findings"}) {
		t.Errorf("the writer of findings/sentinel is %v", lead)
	}
	if got := w.Followers("findings/sentinel"); len(got) != 2 || got[0] != (PortRef{"pages", "findings"}) || got[1] != (PortRef{"work", "findings"}) {
		t.Errorf("the readers of findings/sentinel are %v", got)
	}
	p, ok := w.Port(PortRef{"process", "judge"})
	if !ok || p.Dir != DirAnswer || p.Type != "action" || p.Answers != "verdict" {
		t.Errorf("process.judge is %+v", p)
	}
	if p, _ := w.Port(PortRef{"pages", "findings"}); len(p.Relies) != 1 || p.Relies[0] != "cause" {
		t.Errorf("pages.findings relies on %v", p.Relies)
	}
	if got := w.Instances(); strings.Join(got, ",") != "sentinel,pages,work,process" {
		t.Errorf("instances %v", got)
	}
}
