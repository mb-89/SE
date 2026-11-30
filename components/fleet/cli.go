package fleet

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	"kern/v4/cli"
	"kern/v4/components/github"
)

// Request is what `se fleet check` reads on stdin: what a caller read of the fleet, each issue and
// pull request as GitHub's REST or the session tool's JSON gives it. Issues are the open and the
// closed issues of the tracker, with their state as read; Pulls the open pull requests to the
// integration branch, each with the conclusion of its check run as `check`; Branches origin's
// branches with the time of each tip; Started each in-progress issue's newest Started comment, by
// its number, for those without a branch; Blockers the issues a Blocked by names outside the
// lists, read one by one; Limits the findings of the session tools' answers, the sessions stopped
// on a usage limit and those waiting for input (scripts/limit_restart.py). The settings: the lease, the checkout's repository name, the
// integration branch, whether a person ask says its age, and the moment (RFC 3339; empty: now).
type Request struct {
	Now        string               `json:"now"`
	LeaseHours float64              `json:"lease_hours"`
	Repository string               `json:"repository"`
	Base       string               `json:"base"`
	Ages       bool                 `json:"ages"`
	Issues     []map[string]any     `json:"issues"`
	Pulls      []map[string]any     `json:"pulls"`
	Branches   map[string]time.Time `json:"branches"`
	Started    map[string]Started   `json:"started"`
	Blockers   []map[string]any     `json:"blockers"`
	Limits     []Finding            `json:"limits"`
}

// Verb is the command line's door to the fleet check, `se fleet check`: the Request's JSON on stdin,
// the Findings its CheckWith answers as JSON on stdout. SE's Python reads GitHub and origin's
// branches, which kern's GitHub component cannot list yet, and asks this verb what they hold
// (work_tickets.py fleet-check, through scripts/go_door.py); where Unread names blockers it lacks,
// the caller reads them and asks again. It keeps no check of its own.
var Verb = cli.Verb{
	Name: "fleet",
	Args: "check < request.json",
	Doc:  "check the fleet for stuck or stray work: the reads' JSON on stdin, the findings' JSON on stdout",
	Lead: true,
	Exit: "0 answered, 1 the request could not be read (the reason on stderr), 2 a usage error",
	Run:  runVerb,
}

func runVerb(c *cli.Call) int {
	if c.Lead != "check" {
		fmt.Fprintf(c.Stderr, "%s fleet: the verb is check, not %q\n", c.Name, c.Lead)
		return 2
	}
	found, err := Answer(c.Stdin)
	if err != nil {
		fmt.Fprintf(c.Stderr, "%s fleet check: %v\n", c.Name, err)
		return 1
	}
	out, err := json.Marshal(found)
	if err != nil {
		fmt.Fprintf(c.Stderr, "%s fleet check: %v\n", c.Name, err)
		return 1
	}
	fmt.Fprintf(c.Stdout, "%s\n", out)
	return 0
}

// Answer is CheckWith over the Request read as JSON from in.
func Answer(in io.Reader) (Findings, error) {
	var req Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return Findings{}, fmt.Errorf("the request is no fleet request: %v", err)
	}
	now := Now().UTC()
	if req.Now != "" {
		t, err := time.Parse(time.RFC3339Nano, req.Now)
		if err != nil {
			return Findings{}, fmt.Errorf("now %q is no RFC 3339 time: %v", req.Now, err)
		}
		now = t.UTC()
	}
	started := map[int]Started{}
	for key, st := range req.Started {
		n, err := strconv.Atoi(key)
		if err != nil {
			return Findings{}, fmt.Errorf("started %q is no issue number", key)
		}
		started[n] = st
	}
	checks := map[string]github.Snapshot{}
	for _, p := range req.Pulls {
		n, _ := p["number"].(float64)
		check, _ := p["check"].(string)
		checks[strconv.Itoa(int(n))] = github.Snapshot{Number: int(n),
			Data: map[string]any{"check_runs": []any{map[string]any{"name": CheckName, "conclusion": check}}}}
	}
	limits := req.Limits
	for i := range limits {
		if limits[i].Holds == nil {
			limits[i].Holds = []int{}
		}
	}
	branches := req.Branches
	if branches == nil {
		branches = map[string]time.Time{}
	}
	return CheckWith(In{Issues: family(req.Issues), Pulls: family(req.Pulls), Checks: checks, Branches: branches,
		LeaseHours: req.LeaseHours, Repository: req.Repository, Base: req.Base, Ages: req.Ages}, now,
		Beside{Started: started, Blockers: family(req.Blockers), Limits: limits}), nil
}

// family is the items as the snapshot names hold them, keyed by their number.
func family(items []map[string]any) map[string]github.Snapshot {
	out := map[string]github.Snapshot{}
	for i, d := range items {
		n, _ := d["number"].(float64)
		key := strconv.Itoa(int(n))
		if _, taken := out[key]; taken || n == 0 {
			key = "item." + strconv.Itoa(i)
		}
		out[key] = github.Snapshot{Number: int(n), Data: d}
	}
	return out
}
