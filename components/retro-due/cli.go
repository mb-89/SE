package retrodue

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	"kern/cli"
	"kern/components/github"
)

// Request is what `se retro-due count` reads on stdin: the issues and pull requests a caller
// read, each as GitHub's REST or the session tool's JSON gives it, with its state ("open" or
// "closed") as read; the countdowns' settings (se.toml [retro] and [overhaul]); the tracker the
// pull requests name their issues in, the integration branch, and the moment the days count to
// (RFC 3339; empty: now).
type Request struct {
	Now           string           `json:"now"`
	Issues        []map[string]any `json:"issues"`
	Pulls         []map[string]any `json:"pulls"`
	Tracker       string           `json:"tracker"`
	Base          string           `json:"base"`
	DueAfter      int              `json:"due_after"`
	FailureWeight int              `json:"failure_weight"`
	Days          int              `json:"days"`
	OverhaulAfter int              `json:"overhaul_after"`
	OverhaulDays  int              `json:"overhaul_days"`
}

// Verb is the command line's door to the countdowns, `se retro-due count`: the Request's JSON on
// stdin, the Due its Count answers as JSON on stdout. SE's Python reads GitHub, which kern's
// GitHub component cannot list yet, and asks this verb what the reads make due
// (scripts/retro.py countdowns, through scripts/go_door.py); it keeps no count of its own.
var Verb = cli.Verb{
	Name: "retro-due",
	Args: "count < request.json",
	Doc:  "count what came back since the newest retro and the retros since the newest overhaul: the reads' JSON on stdin, the countdowns' JSON on stdout",
	Lead: true,
	Exit: "0 answered, 1 the request could not be read (the reason on stderr), 2 a usage error",
	Run:  runVerb,
}

func runVerb(c *cli.Call) int {
	if c.Lead != "count" {
		fmt.Fprintf(c.Stderr, "%s retro-due: the verb is count, not %q\n", c.Name, c.Lead)
		return 2
	}
	due, err := Answer(c.Stdin)
	if err != nil {
		fmt.Fprintf(c.Stderr, "%s retro-due count: %v\n", c.Name, err)
		return 1
	}
	out, err := json.Marshal(due)
	if err != nil {
		fmt.Fprintf(c.Stderr, "%s retro-due count: %v\n", c.Name, err)
		return 1
	}
	fmt.Fprintf(c.Stdout, "%s\n", out)
	return 0
}

// Answer is Count over the Request read as JSON from in.
func Answer(in io.Reader) (Due, error) {
	var req Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return Due{}, fmt.Errorf("the request is no retro-due request: %v", err)
	}
	now := Now().UTC()
	if req.Now != "" {
		t, err := time.Parse(time.RFC3339Nano, req.Now)
		if err != nil {
			return Due{}, fmt.Errorf("now %q is no RFC 3339 time: %v", req.Now, err)
		}
		now = t.UTC()
	}
	return Count(In{Issues: family(req.Issues, req.Tracker), Pulls: family(req.Pulls, req.Tracker),
		DueAfter: req.DueAfter, FailureWeight: req.FailureWeight, Days: req.Days,
		OverhaulAfter: req.OverhaulAfter, OverhaulDays: req.OverhaulDays, Tracker: req.Tracker, Base: req.Base}, now), nil
}

// family is the items as the snapshot names hold them, keyed by their number.
func family(items []map[string]any, repo string) map[string]github.Snapshot {
	out := map[string]github.Snapshot{}
	for i, d := range items {
		n, _ := d["number"].(float64)
		key := strconv.Itoa(int(n))
		if _, taken := out[key]; taken || n == 0 {
			key = "item." + strconv.Itoa(i)
		}
		out[key] = github.Snapshot{Repo: repo, Number: int(n), Data: d}
	}
	return out
}
