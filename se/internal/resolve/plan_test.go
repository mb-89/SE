package resolve_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/msg/wiring"
	"se/internal/resolve"
	"se/internal/testkit/golden"
	"se/internal/testkit/hubkit"
)

// dump gives the wiring as text lines: each port with its direction, types, relies and names; each name with its
// lead and its followers.
func dump(w *wiring.Wiring) []string {
	var out []string
	insts := w.Instances()
	sort.Strings(insts)
	out = append(out, fmt.Sprint("instances ", insts))
	names := map[string]bool{}
	for _, r := range w.Ports() {
		p, _ := w.Port(r)
		ns := w.NamesOf(r)
		out = append(out, fmt.Sprintf("port %s %s %s %s relies %v names %v", r, p.Dir, p.Type, p.Answers, p.Relies, ns))
		for _, n := range ns {
			names[n] = true
		}
	}
	var ns []string
	for n := range names {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	for _, n := range ns {
		l, _ := w.Lead(n)
		out = append(out, fmt.Sprintf("name %s lead %s followers %v", n, l, w.Followers(n)))
	}
	return out
}

// followers gives a name line with its followers sorted: their order was that of wiring.yaml, and is that of the
// modules now; no reader depends on it.
func followers(line string) string {
	head, list, ok := strings.Cut(line, " followers [")
	if !ok {
		return line
	}
	fs := strings.Fields(strings.TrimSuffix(list, "]"))
	sort.Strings(fs)
	return head + " followers [" + strings.Join(fs, " ") + "]"
}

// T9 of MOD1.2: the plan of the built-in modules with an empty se.yaml is the wiring of wiring.yaml before the
// move (testdata/wiring.golden.json, first written from it before it went).
func TestBuiltinPlanEqualsWiring(t *testing.T) {
	got := dump(hubkit.Contracts(t).Plan())
	if golden.Renew() {
		b, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile("testdata/wiring.golden.json", append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile("testdata/wiring.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	sorted := func(ls []string) (out []string) { // a join of two branches keeps the lines of both, in any order
		for _, l := range ls {
			out = append(out, followers(l))
		}
		slices.Sort(out)
		return out
	}
	got, want = sorted(got), sorted(want)
	for _, l := range got {
		if !slices.Contains(want, l) {
			t.Errorf("new: %s; remedy: %s", l, golden.Remedy(t))
		}
	}
	for _, l := range want {
		if !slices.Contains(got, l) {
			t.Errorf("gone: %s; remedy: %s", l, golden.Remedy(t))
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d lines, want %d; remedy: %s", len(got), len(want), golden.Remedy(t))
	}
}

// The small modules of the check tests: echo writes echo/last and answers echo/say; show reads echo/last and calls
// log/append, optional; log answers log/append.
const (
	echoMod = "template: manifest/1\nelement: echo\nshort: ech\nports:\n  last: {port: out state, name: echo/last}\n  say: {port: answer request answer, name: echo/say}\n"
	showMod = "template: manifest/1\nelement: show\nshort: sho\nports:\n  last: {port: in state, name: echo/last}\n  log: {port: call log answer, name: log/append, optional: true}\n"
	logMod  = "template: manifest/1\nelement: log\nshort: log\nports:\n  append: {port: answer log answer, name: log/append}\n"
)

// tinyNames are the names of the small modules' catalog.
func tinyNames() wiring.Names {
	return wiring.Names{
		"echo/last":  {Kind: wiring.KindValue, Type: "state"},
		"echo/other": {Kind: wiring.KindValue, Type: "state"},
		"echo/note":  {Kind: wiring.KindValue, Type: "note"},
		"echo/say":   {Kind: wiring.KindRequest, Type: "request", Answers: "answer"},
		"log/append": {Kind: wiring.KindRequest, Type: "log", Answers: "answer"},
	}
}

// modules parses module files given as YAML.
func modules(t *testing.T, srcs ...string) []*resolve.Manifest {
	t.Helper()
	var out []*resolve.Manifest
	for i, s := range srcs {
		m, err := resolve.Parse(fmt.Sprintf("m%d/module.yaml", i), []byte(s))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

// project reads an se.yaml.
func project(t *testing.T, seYAML string) resolve.Project {
	t.Helper()
	p, err := resolve.ReadProject([]byte(seYAML))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// ids gives the IDs of refusals, in order.
func ids(rs []*msg.Refusal) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.ID.String())
	}
	return out
}

// T1 (card): two modules write one name; the check names both and the name, and gives no plan.
func TestCheckTwoWriters(t *testing.T) {
	twin := strings.NewReplacer("element: echo", "element: twin", "short: ech", "short: twi").Replace(echoMod)
	twin = strings.Replace(twin, "  say: {port: answer request answer, name: echo/say}\n", "", 1)
	plan, errs := resolve.Check(resolve.Project{}, tinyNames(), modules(t, echoMod, twin, showMod, logMod))
	if plan != nil || len(errs) != 1 || errs[0].ID != errid.ResolveWriterTwo {
		t.Fatalf("plan %v, errors %v; want one %s and no plan", plan, ids(errs), errid.ResolveWriterTwo)
	}
	for _, w := range []string{"echo.last", "twin.last", "echo/last"} {
		if !strings.Contains(errs[0].Error(), w) {
			t.Errorf("the error does not name %s: %v", w, errs[0])
		}
	}
}

// T2 (card): a needed name has no writer among the candidates: the error names it, and nothing loads.
func TestCheckMissingWriter(t *testing.T) {
	show := strings.Replace(showMod, "name: log/append, optional: true", "name: log/append", 1)
	plan, errs := resolve.Check(resolve.Project{}, tinyNames(), modules(t, echoMod, show))
	if plan != nil || len(errs) != 1 || errs[0].ID != errid.ResolveNameMissing || !strings.Contains(errs[0].Error(), "log/append") {
		t.Fatalf("plan %v, errors %v; want one %s for log/append", plan, errs, errid.ResolveNameMissing)
	}
	echoGone := modules(t, showMod, logMod)
	if _, errs := resolve.Check(resolve.Project{}, tinyNames(), echoGone); len(errs) != 1 || errs[0].ID != errid.ResolveNameMissing {
		t.Errorf("a reader of echo/last with no writer: %v; want %s", ids(errs), errid.ResolveNameMissing)
	}
}

// T3: an optional reader or caller with no writer or responder gives a plan.
func TestCheckOptionalPort(t *testing.T) {
	plan, errs := resolve.Check(resolve.Project{}, tinyNames(), modules(t, echoMod, showMod))
	if len(errs) > 0 || plan == nil {
		t.Fatalf("errors %v; want a plan", errs)
	}
	if _, ok := plan.Wiring.Lead("log/append"); ok {
		t.Error("log/append has a responder with no log module")
	}
}

// T4: connect: moves a port to another name; its readers follow only by their own names.
func TestConnectOverride(t *testing.T) {
	p := project(t, "components:\n  se:\n    connect:\n      echo.last: echo/other\n      show.last: echo/other\n")
	plan, errs := resolve.Check(p, tinyNames(), modules(t, echoMod, showMod, logMod))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if l, _ := plan.Wiring.Lead("echo/other"); l != (wiring.PortRef{Instance: "echo", Port: "last"}) {
		t.Errorf("the lead of echo/other is %v, want echo.last", l)
	}
	if _, ok := plan.Wiring.Lead("echo/last"); ok {
		t.Error("echo/last still has a writer")
	}
}

// T5: a direct link binds a port to another module's port and gives the info resolve.link.direct; a link to an
// unknown module, or a connect: of an unknown port, gives resolve.link.unknown.
func TestDirectLink(t *testing.T) {
	p := project(t, "components:\n  se:\n    connect:\n      show.last: echo.last\n")
	plan, errs := resolve.Check(p, tinyNames(), modules(t, echoMod, showMod, logMod))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if len(plan.Info) != 1 || plan.Info[0].ID != errid.ResolveLinkDirect {
		t.Errorf("info %v; want one %s", ids(plan.Info), errid.ResolveLinkDirect)
	}
	if got := plan.Wiring.NamesOf(wiring.PortRef{Instance: "show", Port: "last"}); len(got) != 1 || got[0] != "echo/last" {
		t.Errorf("show.last reads %v, want echo/last", got)
	}
	for _, se := range []string{
		"components:\n  se:\n    connect:\n      show.last: ghost.last\n",
		"components:\n  se:\n    connect:\n      ghost.last: echo/last\n",
	} {
		_, errs := resolve.Check(project(t, se), tinyNames(), modules(t, echoMod, showMod, logMod))
		if len(errs) != 1 || errs[0].ID != errid.ResolveLinkUnknown {
			t.Errorf("%q: %v; want one %s", se, ids(errs), errid.ResolveLinkUnknown)
		}
	}
}

// T6: a connect: to a name of another type gives resolve.type.mismatch.
func TestTypeMismatch(t *testing.T) {
	p := project(t, "components:\n  se:\n    connect:\n      echo.last: echo/note\n")
	_, errs := resolve.Check(p, tinyNames(), modules(t, echoMod, showMod, logMod))
	if !slices.Contains(ids(errs), errid.ResolveTypeMismatch.String()) {
		t.Errorf("errors %v; want %s", ids(errs), errid.ResolveTypeMismatch)
	}
}

// T7: a reload with a broken se.yaml keeps the old plan and gives the errors; a good one gives the new plan.
func TestReloadKeepsOld(t *testing.T) {
	ms := modules(t, echoMod, showMod, logMod)
	old, errs := resolve.Check(resolve.Project{}, tinyNames(), ms)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	bad := project(t, "components:\n  se:\n    connect:\n      echo.last: echo/note\n")
	got, errs := resolve.Reload(old, bad, tinyNames(), ms)
	if got != old || len(errs) == 0 {
		t.Errorf("a broken reload: plan changed %v, errors %v; want the old plan and the errors", got != old, ids(errs))
	}
	good := project(t, "components:\n  se:\n    connect:\n      echo.last: echo/other\n      show.last: echo/other\n")
	if got, errs = resolve.Reload(old, good, tinyNames(), ms); got == old || len(errs) > 0 {
		t.Errorf("a good reload: new plan %v, errors %v", got != old, errs)
	}
}

// A person who makes an error in se.yaml reads which line has it: the answer of a command shows the first line of a cause.
func TestReadProjectNamesTheLine(t *testing.T) {
	_, err := resolve.ReadProject([]byte("some plain words\n"))
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause != "se.yaml does not read: line 1: the str `some pl...` does not fit here" {
		t.Errorf("%v; want the line and the text", err)
	}
}

// ER1.7: two modules with one short name are refused, and the refusal names both.
func TestShortNameTwice(t *testing.T) {
	other := strings.Replace(showMod, "short: sho", "short: ech", 1)
	_, errs := resolve.Check(resolve.Project{}, tinyNames(), modules(t, echoMod, other, logMod))
	if len(errs) != 1 || errs[0].ID != errid.ResolveDeclaredTwice || !strings.Contains(errs[0].Cause, "echo and show") {
		t.Errorf("%v; want one refusal that names echo and show", errs)
	}
}
