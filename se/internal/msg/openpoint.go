package msg

import (
	"regexp"
	"slices"
	"strings"
)

// This file is the one table of open points (PS2.12). An open point is what a piece of work could not settle: each says how
// much it matters and where it goes. The table is the one of the issues, so a row can be copied into an issue as it is.

// PointsHeading is the heading of the section that holds the table; NoPoints is what stands there for none.
const (
	PointsHeading = "Open points"
	NoPoints      = "none"
)

// pointHead gives the columns of the table. How much a point matters stands in the cell Problem.
func pointHead() []string {
	return []string{"ID", "Point", "Problem", "Needs", "Why not you", "Proposal", "Disposition"}
}

// The words of an open point, as #OpenPoint in contracts.cue has them.
func needs() []string  { return []string{"decision", "mechanism", "access", "design"} }
func levels() []string { return []string{"high", "medium", "low"} }

var (
	pointID   = regexp.MustCompile(`^OP[0-9]+$`)
	pointGoes = regexp.MustCompile(`^(#[0-9]+|[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[0-9]+|chapter [0-9]+|backlog|person|now)$`)
)

// Faults gives what is wrong with the point, one text each, such as "has no proposal".
func (p OpenPoint) Faults() []string {
	var out []string
	if !pointID.MatchString(p.ID) {
		out = append(out, `has the ID "`+p.ID+`", which is not OP and a number`)
	}
	for _, c := range [][2]string{{"point", p.Point}, {"problem", p.Problem}, {"why you cannot settle it", p.WhyNot}, {"proposal", p.Proposal}} {
		if strings.TrimSpace(c[1]) == "" {
			out = append(out, "has no "+c[0])
		}
	}
	if !slices.Contains(needs(), p.Needs) {
		out = append(out, `needs "`+p.Needs+`", which is not one of `+strings.Join(needs(), ", "))
	}
	switch {
	case p.Criticality == "":
		out = append(out, `does not say how much it matters: write "Criticality: `+strings.Join(levels(), `", "`)+`"`)
	case !slices.Contains(levels(), p.Criticality):
		out = append(out, `has the criticality "`+p.Criticality+`", which is not one of `+strings.Join(levels(), ", "))
	}
	if p.Disposition != "" && !pointGoes.MatchString(p.Disposition) {
		out = append(out, `goes to "`+p.Disposition+`", which is no issue (#12, owner/name#12), no later chapter (chapter 6), not backlog, not now and not person`)
	}
	return out
}

// PointTable gives the table of the points, or the word none.
func PointTable(ps []OpenPoint) string {
	if len(ps) == 0 {
		return NoPoints + "\n"
	}
	row := func(cells []string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	head := pointHead()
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

// Cells gives the cells of a row; a | written as \| is a part of its cell.
func Cells(row string) []string {
	const bar = "\x00"
	row = strings.ReplaceAll(strings.TrimPrefix(row, "|"), `\|`, bar)
	row = strings.TrimSuffix(strings.TrimSpace(row), "|")
	out := strings.Split(row, "|")
	for i, c := range out {
		out[i] = strings.ReplaceAll(strings.TrimSpace(c), bar, "|")
	}
	return out
}
