package checks

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
)

// Two branches take the next free number while they are apart: chk-112 for one rule, and chk-112 for another. Git can join the two
// lines without a conflict, and then one number means two things.

// NumberRule is the rule of a registered number that a join has twice.
const NumberRule = string(errid.JoinNumber)

// standing is a number at its place.
type standing struct {
	registered
	path string
}

func (p standing) String() string { return fmt.Sprintf("%s:%d (%s)", p.path, p.line, p.what) }

// twice gives the numbers for which each side of the join brought a thing of its own, each with the two places at to. files are the
// files in which the join differs from its parents: a thing of one side stands in a file that the other side has otherwise.
func (r reader) twice(j sio.Join, to string, files []string) ([][2]standing, error) {
	of := func(ref string) (map[string][]standing, error) {
		out := map[string][]standing{}
		for _, p := range files {
			h, err := r.file(ref, p)
			if err != nil {
				return nil, err
			}
			for _, n := range h.numbers {
				if !slices.ContainsFunc(out[n.id], func(o standing) bool { return o.what == n.what && o.path == p }) {
					out[n.id] = append(out[n.id], standing{n, p})
				}
			}
		}
		return out, nil
	}
	here, err := of(j.ID)
	if err != nil {
		return nil, err
	}
	var out [][2]standing
	var now map[string][]standing
	var sides []map[string][]standing
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id, ps := range here {
			if len(ps) > 1 && !yield(id) {
				return
			}
		}
	}) {
		if sides == nil {
			for _, p := range j.Parents {
				side, err := of(p)
				if err != nil {
					return nil, err
				}
				sides = append(sides, side)
			}
			if now, err = of(to); err != nil {
				return nil, err
			}
		}
		same := func(a standing) func(standing) bool {
			return func(b standing) bool { return a.what == b.what && a.path == b.path }
		}
		one := slices.ContainsFunc(sides, func(s map[string][]standing) bool { return len(s[id]) > 1 }) // no work of this join
		if ps := now[id]; !one && len(ps) > 1 && slices.ContainsFunc(here[id], same(ps[0])) && slices.ContainsFunc(here[id], same(ps[1])) {
			out = append(out, [2]standing{ps[0], ps[1]})
		}
	}
	return out, nil
}

// numberForm cuts a number into what stands before its digits, and the digits.
var numberForm = regexp.MustCompile(`^(.*?)(\d+)$`)

// free gives the next number of the kind of id: over the files at to and on each branch of the remote that this clone has, for
// another branch can have taken it already. "" when id ends in no digits.
func (r reader) free(id, remote, to string, files []string) string {
	m := numberForm.FindStringSubmatch(id)
	if m == nil {
		return ""
	}
	refs := []string{to}
	if tips, err := r.g.RemoteTips(remote); remote != "" && err == nil {
		for _, tip := range tips {
			refs = append(refs, tip)
		}
	}
	most := 0
	for _, ref := range refs {
		for _, p := range files {
			h, _ := r.file(ref, p) // a branch that cannot be read counts for nothing
			for _, n := range h.numbers {
				if o := numberForm.FindStringSubmatch(n.id); o != nil && o[1] == m[1] {
					i, _ := strconv.Atoi(o[2])
					most = max(most, i)
				}
			}
		}
	}
	return m[1] + fmt.Sprintf("%0*d", len(m[2]), most+1)
}

// numberFinding is the finding of a number at two places.
func (r reader) numberFinding(j sio.Join, s Span, ps [2]standing) Finding {
	title, _, _ := strings.Cut(j.Message, "\n")
	remedy := "give one of the two another number"
	if n := r.free(ps[0].id, s.Remote, s.To, []string{ps[0].path, ps[1].path}); n != "" {
		remedy = fmt.Sprintf("give %s the number %s, which no branch here has, and change what names it", ps[1].what, n)
	}
	return Finding{Rule: NumberRule, Path: ps[1].path, Line: ps[1].line, Severity: "error",
		Cause: fmt.Sprintf("the join %.7s (%s) has %s twice: at %s and at %s", j.ID, title, ps[0].id, ps[0], ps[1]), Remedy: remedy}
}
