package resolve_test

import (
	"slices"
	"strings"
	"testing"

	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// T1 of MOD1.14 (card): for a port, only catalog names of its kind and type are offered; a name of another type
// is not.
func TestCompleteOffersOnlyMatchingTypes(t *testing.T) {
	names, err := fakehub.Contracts(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	ms := builtinModules(t)
	got := resolve.Complete(all(resolve.Project{}, ms), names, ms, "work.status")
	if !slices.Contains(got, "work/state") {
		t.Errorf("work.status (out state): %v; want work/state", got)
	}
	for _, v := range got {
		if n, ok := names[v]; ok && n.Type != "state" {
			t.Errorf("work.status: offers %s of type %s", v, n.Type)
		}
	}
	if slices.Contains(got, "findings/checks") || slices.Contains(got, "notes/open") {
		t.Errorf("work.status: offers a name of another type: %v", got)
	}
	if got := resolve.Complete(all(resolve.Project{}, ms), names, ms, "ghost.port"); got != nil {
		t.Errorf("a key that is no port: %v", got)
	}
}

// T2 of MOD1.14: a reader is offered the links to other modules' writers of its type.
func TestCompleteOffersLinks(t *testing.T) {
	ms := modules(t, echoMod, showMod, logMod)
	got := resolve.Complete(all(resolve.Project{}, ms), tinyNames(), ms, "show.last")
	if !slices.Contains(got, "echo.last") || !slices.Contains(got, "echo/last") {
		t.Errorf("show.last: %v; want echo/last and the link echo.last", got)
	}
	for _, v := range got {
		if strings.HasPrefix(v, "show.") {
			t.Errorf("show.last is offered a link to its own module: %s", v)
		}
	}
}

// T3 of MOD1.14: each value offered, put in connect:, passes Check.
func TestCompleteValuesPassCheck(t *testing.T) {
	names, err := fakehub.Contracts(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	ms := builtinModules(t)
	n := 0
	for _, m := range ms {
		for port := range m.Ports {
			key := m.Element + "." + port
			for _, v := range resolve.Complete(all(resolve.Project{}, ms), names, ms, key) {
				n++
				if _, errs := check(resolve.Project{Connect: map[string]string{key: v}}, names, ms); len(errs) > 0 {
					t.Errorf("%s: %s is offered but fails the check: %v", key, v, errs[0])
				}
			}
		}
	}
	if n == 0 {
		t.Error("no value offered for any port")
	}
}
