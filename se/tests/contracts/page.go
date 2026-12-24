package contracts

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/msg/wiring"
)

// Page gives the page of the contracts. faults are those of Check, and known the errors that stood
// there before the page read the source.
func Page(s Source, cs []Case, faults []Fault, known []string) string {
	names := s.names()
	var values, requests, examples, errors int
	for _, n := range names {
		c := s.Contracts[n]
		if c.Kind == wiring.KindValue {
			values++
		} else {
			requests++
		}
		examples += len(c.Examples.Keys)
		errors += len(c.Errors.Keys)
	}
	count, always := map[wiring.Dir]int{}, 0
	for _, c := range cs {
		if c.Always {
			always++
		} else {
			count[c.Dir]++
		}
	}
	fresh, _ := Sort(faults, known)
	warnings := 0
	for _, f := range faults {
		if f.Warning {
			warnings++
		}
	}
	md := []string{"# 6.3 Contracts between elements", "",
		"Generated from the contracts that SE runs: `" + ContractsSource + "`, and the `contract.cue`, `examples.cue` and `module.yaml` of each module. " +
			"Do not edit it: run `go run ./tests/contracts/write contracts.md` in `se/`. A value has one writer and any number of readers; a request has any number of " +
			"callers and one responder. Every message crosses the hub; no element names another. Each contract test runs in " +
			"the element's own suite with the kit of MSG1, against the CUE contract of its name. No test needs judgement: " +
			"each line below comes from a fixed rule per port direction (contract-language-research.md section 5).", "",
		fmt.Sprintf("Check: %d errors, %d known errors, %d warnings. %d values, %d requests, %d types, %d instances, %d outside things.",
			len(fresh), len(faults)-warnings-len(fresh), warnings, values, requests, len(s.Types), len(s.Instances), len(s.Outside)), "",
		fmt.Sprintf("Counts: %d examples, %d error cases, %d generated tests (%d responder, %d caller, %d writer, %d reader), and %d checks that are always on.",
			examples, errors, count[wiring.DirAnswer]+count[wiring.DirCall]+count[wiring.DirOut]+count[wiring.DirIn], count[wiring.DirAnswer], count[wiring.DirCall], count[wiring.DirOut], count[wiring.DirIn], always), ""}
	if len(faults) > 0 {
		md = append(md, "## Check", "", "A known error stood there before this page read the contracts that SE runs. A new one is refused.", "")
		for _, f := range faults {
			kind := "error"
			switch {
			case f.Warning:
				kind = "warning"
			case slices.Contains(known, f.Text):
				kind = "known error"
			}
			md = append(md, "- "+kind+": "+f.Text)
		}
		md = append(md, "")
	}
	md = append(md, "## The rules", "",
		"- Responder, per request: one test per example; one per error case; one F64 test per example whose ask meets `act`; one for a newer major version.",
		"- Caller, per caller instance: one test per example and one per error case. One proof test for a reserved act when the caller is not the agent. The check of every ask against `assume` is always on.",
		"- Writer, per value: one test per example and one for the default. The check of every message against the invariant is always on.",
		"- Reader, per reader instance: one test for the default, one per example, one for a newer major version. A reader of a family has the tests of the family, and each writer those of its member.",
		"- The fake hub answers each call from the example's `calls` and fails the test on any other call. The one exception is `log/append`: the fake hub answers it for every caller, and a listed `log/append` call must happen.",
		"- Where a scripted reply or a fake answer has a field that is only a constraint, the kit puts in a sample that meets it.",
		"- An error case tests something no example tests: its ask breaks `assume`, or its inputs (given, outside, steps, calls, ask) differ from those of every example.",
		"- Left out for now: the `rapid` test \"answers any ask within assume\" (open point 5 of the research).", "",
		"## Choices", "", "Choices between code that the contracts make (DEC-U34). No person reviews them.", "")
	for _, c := range s.Choices {
		md = append(md, "- "+c)
	}
	md = append(md, "")
	if len(s.Open) > 0 {
		md = append(md, "## Open", "")
		for _, o := range s.Open {
			md = append(md, "- "+o)
		}
		md = append(md, "")
	}
	md = append(md, "## Names", "", "| Name | Kind | Type | Writer or responder | Readers or callers | Examples | Error cases |", "|---|---|---|---|---|---|---|")
	for _, n := range names {
		c := s.Contracts[n]
		lead, _ := s.Wiring.Lead(n)
		var rest []string
		for _, p := range s.Wiring.Readers(n) {
			rest = append(rest, p.Instance)
		}
		slices.Sort(rest)
		kind, carries := c.Kind, c.Type
		if c.Kind == wiring.KindRequest {
			carries = c.Asks + " → " + c.Answers
			if c.Reserved {
				kind += " (act)"
			}
		}
		md = append(md, fmt.Sprintf("| `%s` | %s | %s | %s | %s | %d | %d |", n, kind, carries, lead.Instance, strings.Join(slices.Compact(rest), ", "), len(c.Examples.Keys), len(c.Errors.Keys)))
	}
	md = append(md, "", Markdown(s, cs))
	files := fixtures(s)
	md = append(md, "## Fixtures", "", fmt.Sprintf("The examples name %d fixture files (MSG1 D4). They are written with the kit.", len(files)), "")
	for _, f := range files {
		md = append(md, "- `"+f+"`")
	}
	md = append(md, "", "## Element pairs against 5.5", "",
		"A row: a message goes from the first element to the second, as in 5.5. A request goes both ways: the call to the responder, its answer back (marked). 5.5 gave an upper bound.", "",
		"| From | To | Names |", "|---|---|---|")
	now, old := pairs(s), pairsOf(s.Pairs)
	order := func(a, b [2]string) int { return strings.Compare(a[0]+"\x00"+a[1], b[0]+"\x00"+b[1]) }
	var fresher, dropped [][2]string
	for _, p := range slices.SortedFunc(maps.Keys(now), order) {
		md = append(md, fmt.Sprintf("| %s | %s | %s |", p[0], p[1], strings.Join(slices.Sorted(maps.Keys(now[p])), ", ")))
		if !old[p] {
			fresher = append(fresher, p)
		}
	}
	for _, p := range slices.SortedFunc(maps.Keys(old), order) {
		if now[p] == nil {
			dropped = append(dropped, p)
		}
	}
	md = append(md, listed("New", fresher)...)
	md = append(md, listed("Dropped", dropped)...)
	md = append(md, "")
	return strings.Join(md, "\n")
}

// listed gives the element pairs, which are in order, as one line for each first element.
func listed(what string, pairs [][2]string) []string {
	md := []string{"", fmt.Sprintf("%s against 5.5 (%d), from each element to the elements listed:", what, len(pairs)), ""}
	for i, p := range pairs {
		if i > 0 && pairs[i-1][0] == p[0] {
			md[len(md)-1] += ", " + p[1]
			continue
		}
		md = append(md, "- "+p[0]+" to "+p[1])
	}
	return md
}

var fixture = regexp.MustCompile(`"fixture":\s*"([^"]+)"`)

// fixtures gives the fixture files that the examples name, sorted.
func fixtures(s Source) []string {
	seen := map[string]bool{}
	for _, raw := range s.doc {
		for _, m := range fixture.FindAllStringSubmatch(string(raw), -1) {
			seen[m[1]] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// pairs gives the names that go from one element to another.
func pairs(s Source) map[[2]string]map[string]bool {
	out := map[[2]string]map[string]bool{}
	element := func(inst string) string { e, _, _ := strings.Cut(s.Instances[inst].Element, " ("); return e }
	for _, n := range s.names() {
		lead, ok := s.Wiring.Lead(n)
		if !ok {
			continue
		}
		flow := func(from, to, label string) {
			p := [2]string{element(from), element(to)}
			if p[0] == p[1] {
				return
			}
			if out[p] == nil {
				out[p] = map[string]bool{}
			}
			out[p][label] = true
		}
		for _, r := range s.Wiring.Readers(n) {
			if s.Contracts[n].Kind == wiring.KindValue {
				flow(lead.Instance, r.Instance, n)
				continue
			}
			flow(r.Instance, lead.Instance, n)
			flow(lead.Instance, r.Instance, n+" (answer)")
		}
	}
	return out
}

var pairRow = regexp.MustCompile(`(?m)^\| ([A-Z][a-z ]+) \| ([A-Z][a-z ]+) \| [a-z, ]+ \|\s*$`)

// pairsOf gives the element pairs of the table of 5.5. The element Help had the name Explain there.
func pairsOf(text string) map[[2]string]bool {
	out := map[[2]string]bool{}
	now := func(e string) string { return strings.ReplaceAll(e, "Explain", "Help") }
	for _, m := range pairRow.FindAllStringSubmatch(text, -1) {
		out[[2]string{now(m[1]), now(m[2])}] = true
	}
	return out
}
