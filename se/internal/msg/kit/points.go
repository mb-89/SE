package kit

import (
	"strings"

	"se/internal/msg"
)

// PointTable gives the table of the points as an agent writes it into a report, or the word none.
func PointTable(ps []msg.OpenPoint) string {
	if len(ps) == 0 {
		return msg.NoPoints + "\n"
	}
	row := func(cells []string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	head := msg.PointHead()
	out := row(head) + strings.Repeat("|---", len(head)) + "|\n"
	for _, p := range ps {
		problem := p.Problem
		if p.Criticality != "" {
			problem = "Criticality: " + p.Criticality + ". " + problem
		}
		out += row([]string{p.ID, p.Point, problem, p.Needs, p.WhyNot, p.Proposal, p.Disposition})
	}
	return out
}
