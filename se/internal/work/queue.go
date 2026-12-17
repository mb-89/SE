package work

import (
	"slices"

	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/work/plan"
)

// PackagesName is the value of the person's queue: every package of the plan with its state (WQ5.1).
const PackagesName = "work/packages"

// Refresh reads the plan of every iteration of repo (WQ2.1) and writes work/packages on port, the port of the
// instance work. Q, the count of the waiting packages (state.Queue), then equals the cockpit's "Waiting for you": a
// waiting package with a problem of the cockpit's item checks is left out, as the cockpit lists it under Problems.
// It gives the problems by package ID.
func Refresh(h issues.Host, repo string, port sio.HubPort) (map[string][]string, error) {
	p, err := plan.ReadAll(h, repo)
	if err != nil {
		return nil, err
	}
	ms := []msg.Message{}
	for _, k := range p.Packages {
		waiting := k.State == "input waiting" || k.State == "output waiting"
		if waiting && len(p.Problems[k.ID]) > 0 {
			continue
		}
		if slices.ContainsFunc(ms, func(m msg.Message) bool { return m.(*msg.Package).ID == k.ID }) {
			continue // one package per ID: the set is keyed by it
		}
		k := k
		ms = append(ms, &k)
	}
	return p.Problems, port.Write(PackagesName, ms...)
}
