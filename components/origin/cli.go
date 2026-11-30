// se:template se/go-package 1.0.0

package origin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"kern/v4/cli"
	"kern/v4/git"
)

// BranchesRequest is what `se origin branches` reads on stdin: the checkout, and whether to fetch
// origin's branches first, pruning those it no longer has.
type BranchesRequest struct {
	Dir   string `json:"dir"`
	Fetch bool   `json:"fetch"`
}

// Fetch brings the checkout's refs/remotes/origin to origin's branches, through kern's git door; a
// test replaces it.
var Fetch = func(dir string) error {
	_, err := git.Run(context.Background(), dir, "fetch", "-q", "--prune", "origin", "+refs/heads/*:refs/remotes/origin/*")
	return err
}

// Branches answers a BranchesRequest read as JSON from in: origin's branches, each with the
// committer time of its tip (Read), fetched first where it asks.
func Branches(in io.Reader) (map[string]time.Time, error) {
	var req BranchesRequest
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return nil, fmt.Errorf("the request is no origin request: %v", err)
	}
	if req.Dir == "" {
		return nil, fmt.Errorf("the request names no dir: the checkout whose origin it reads")
	}
	if req.Fetch {
		if err := Fetch(req.Dir); err != nil {
			return nil, err
		}
	}
	return Read(req.Dir)
}

// Verb is `se origin branches`: origin's branches of a checkout, fetched where asked, the one read of
// them SE's Python asks (work_tickets.py fleet_branches, through scripts/go_door.py).
var Verb = cli.Verb{
	Name: Name,
	Args: "branches < request.json",
	Doc:  "origin's branches of a checkout with the time of each tip: the request's JSON on stdin, the branches' JSON on stdout",
	Lead: true,
	Exit: "0 answered, 1 the request could not be read or git failed (the reason on stderr), 2 a usage error",
	Run: func(c *cli.Call) int {
		if c.Lead != "branches" {
			fmt.Fprintf(c.Stderr, "%s origin: the verb is branches, not %q\n", c.Name, c.Lead)
			return 2
		}
		found, err := Branches(c.Stdin)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s origin branches: %v\n", c.Name, err)
			return 1
		}
		data, _ := json.Marshal(found)
		fmt.Fprintf(c.Stdout, "%s\n", data)
		return 0
	},
}
