package main

import (
	"fmt"

	"kern/v4/cli"
	reviewdue "se/components/review-due"
)

// reviewDueVerb is SE's one review trigger on the command line (components/review-due): the
// request's JSON on stdin, both kinds' countdowns as JSON on stdout. SE's Python asks it through
// scripts/review_door.py and keeps no trigger of its own.
var reviewDueVerb = cli.Verb{
	Name: "review-due",
	Args: "< request.json",
	Doc:  "when a retro or an overhaul is due: the request's JSON on stdin, both countdowns' JSON on stdout",
	Exit: "0 answered, 1 refused (the reason on stderr)",
	Run: func(c *cli.Call) int {
		if err := reviewdue.Serve(c.Stdin, c.Stdout); err != nil {
			fmt.Fprintf(c.Stderr, "%s review-due: %v\n", c.Name, err)
			return 1
		}
		return 0
	},
}

// reviewFilingVerb is the review's filing stage on the command line (components/review-due
// filing.go): a run's state, the writes of its report, an outcome and a blessing, and the filing
// check's verdict. SE's Python asks it through scripts/review_door.py and keeps none of its own.
var reviewFilingVerb = cli.Verb{
	Name: "review-filing",
	Args: "< request.json",
	Doc:  "a review run's filing state and writes: the request's JSON on stdin (ask: state, report, outcome, bless or gate), the answer's JSON on stdout",
	Exit: "0 answered, 1 refused (the reason on stderr)",
	Run: func(c *cli.Call) int {
		if err := reviewdue.ServeFiling(c.Stdin, c.Stdout); err != nil {
			fmt.Fprintf(c.Stderr, "%s review-filing: %v\n", c.Name, err)
			return 1
		}
		return 0
	},
}
