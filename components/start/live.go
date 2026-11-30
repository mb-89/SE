package start

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"

	"kern/v4/bus"
	"kern/v4/host"
)

// What is due in the work, live from the core that runs in the project's checkout: SE's Go
// components write `fleet/findings` and `retro-due/due` (components/README.md); where no core
// runs, or it does not answer within the wait, the greeting falls back to its cached work check.

// liveWait bounds the connection and each name: well within the greeting's budget.
const liveWait = 300 * time.Millisecond

const (
	fleetName = "fleet/findings"
	retroName = "retro-due/due"
	queueName = "work-queue/queue"
)

// CoreNames is each of names as the core in the checkout at root holds it; nil where no core runs
// there, it does not answer, or it provides none of them.
func CoreNames(ctx context.Context, root string, names []string) Object {
	if root == "" {
		return nil
	}
	standing, err := host.ReadStanding(root)
	if err != nil {
		return nil
	}
	nc, err := bus.Dial(standing.Bus, bus.Client, standing.Users[bus.Client], nats.Timeout(liveWait))
	if err != nil {
		return nil
	}
	defer nc.Close()
	found := Object{}
	for _, name := range names {
		body, _ := json.Marshal(map[string]string{"name": name})
		asked, cancel := context.WithTimeout(ctx, liveWait)
		m, err := nc.RequestWithContext(asked, bus.Get+bus.Subject(name), body)
		cancel()
		if err != nil {
			return nil
		}
		var answer struct {
			Value    any    `json:"value"`
			Provided bool   `json:"provided"`
			Error    string `json:"error"`
		}
		d := json.NewDecoder(bytes.NewReader(m.Data))
		d.UseNumber()
		if d.Decode(&answer) != nil {
			return nil
		}
		if answer.Provided && answer.Error == "" {
			found[name] = answer.Value
		}
	}
	if len(found) == 0 {
		return nil
	}
	return found
}

func isInt(v any) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	_, err := n.Int64()
	return err == nil
}

func orEmpty(v any) any {
	if truthy(v) {
		return v
	}
	return []any{}
}

// LiveWork is what is due in the work from the names the core holds (CoreNames), in the
// greeting's work-check shape: a retro part, an overhaul part where its countdown is on and a
// fleet part, each marked `"from": "kern"`, and only where the core has read GitHub issues for
// it; the fleet's only from a complete read. Nil where it names none.
func LiveWork(names Object) Object {
	if names == nil {
		return nil
	}
	work := Object{}
	if fleet, ok := names[fleetName].(map[string]any); ok && truthy(fleet["issues"]) && truthy(fleet["complete"]) {
		findings := []any{}
		list, _ := fleet["findings"].([]any)
		for _, f := range list {
			finding, _ := f.(map[string]any)
			findings = append(findings, map[string]any{"kind": finding["kind"], "issue": finding["issue"]})
		}
		work["fleet"] = map[string]any{"findings": findings, "issues": fleet["issues"], "from": "kern"}
	}
	if retro, ok := names[retroName].(map[string]any); ok && truthy(retro["issues"]) {
		work["retro"] = map[string]any{"count": retro["count"], "landed": retro["landed"],
			"failed": retro["failed"], "due_after": retro["due_after"], "due": retro["due"],
			"reason": retro["reason"], "open": orEmpty(retro["open"]), "issues": retro["issues"], "from": "kern"}
		// Only a core whose overhaul countdown is on (overhaul-after or overhaul-days above 0)
		// names the overhaul part.
		after, days := retro["overhaul_after"], retro["overhaul_days"]
		on := false
		for _, v := range []any{after, days} {
			if isInt(v) {
				n, _ := v.(json.Number).Int64()
				on = on || n > 0
			}
		}
		if isInt(retro["retros"]) && on {
			work["overhaul"] = map[string]any{"count": retro["retros"], "due_after": after,
				"due": retro["overhaul_due"], "reason": retro["overhaul_reason"],
				"open": orEmpty(retro["overhaul_open"]), "issues": retro["issues"], "from": "kern"}
		}
	}
	// The work queue's head for SE (components/work-queue), from a complete read only.
	if queue, ok := names[queueName].(map[string]any); ok && queue["complete"] == true {
		list, _ := queue["entries"].([]any)
		for _, e := range list {
			if item, _ := e.(map[string]any); item["role"] == "se" {
				work["queue"] = map[string]any{"place": item["place"], "repo": item["repo"], "number": item["number"],
					"title": item["title"], "step": item["step"], "from": "kern"}
				break
			}
		}
	}
	if len(work) == 0 {
		return nil
	}
	return work
}

// CoreWork is LiveWork of the core in the checkout at root.
func CoreWork(ctx context.Context, root string) Object {
	return LiveWork(CoreNames(ctx, root, []string{fleetName, retroName, queueName}))
}
