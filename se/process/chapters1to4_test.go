package processfiles_test

import (
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/process"
	processfiles "se/process"
)

// chapters1to4 loads chapters/kickoff.cue and chapters/1-4/ only, so files of other chapters do not count.
func chapters1to4(t *testing.T) []process.Use { return loadChapters(t, "chapters/1-4/") }

// loadChapters loads chapters/kickoff.cue and the given folders of chapters/, so files of other chapters do not count.
func loadChapters(t *testing.T, dirs ...string) []process.Use {
	t.Helper()
	fsys := fstest.MapFS{}
	err := fs.WalkDir(processfiles.Chapters, "chapters", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (p != "chapters/kickoff.cue" && !slices.ContainsFunc(dirs, func(d string) bool { return strings.HasPrefix(p, d) })) {
			return err
		}
		b, err := fs.ReadFile(processfiles.Chapters, p)
		fsys[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	m, fds := process.Load(fsys)
	if len(fds) != 0 {
		t.Fatalf("findings: %v", fds)
	}
	return m.Uses()
}

// export reads the board's text export, the source of the port (PS1.3 C13).
func export(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../board-export/work.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// boardStep is a step of the export's chapter sections.
type boardStep struct{ id, name string }

var (
	chapterHead = regexp.MustCompile(`^# Chapter (\d+) `)
	stepLine    = regexp.MustCompile(`^(\d+)\.(\d+) (.+)$`)
)

// boardSteps gives the steps of chapters 1 to 4 in the export, gate preparation left out, and the chapters with a
// kickoff.
func boardSteps(t *testing.T, text string) ([]boardStep, []int) {
	t.Helper()
	var out []boardStep
	var kickoffs []int
	seen := map[string]bool{}
	chapter := 0
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "# ") {
			chapter = 0
			if m := chapterHead.FindStringSubmatch(l); m != nil {
				chapter, _ = strconv.Atoi(m[1])
			}
			continue
		}
		if chapter < 1 || chapter > 4 {
			continue
		}
		if l == "Kickoff" && !slices.Contains(kickoffs, chapter) {
			kickoffs = append(kickoffs, chapter)
		}
		m := stepLine.FindStringSubmatch(l)
		if m == nil || m[1] != strconv.Itoa(chapter) || m[3] == "Gate preparation" {
			continue
		}
		id := m[1] + "." + m[2]
		if !seen[id] {
			seen[id] = true
			out = append(out, boardStep{id, m[3]})
		}
	}
	return out, kickoffs
}

// rowField maps a row name of a step model table to its field.
var rowField = map[string]string{"Suppliers": "suppliers", "Inputs": "inputs", "Process": "process",
	"Outputs": "outputs", "Customers": "customers", "Enablers": "enablers", "Why the step pays": "why",
	"Skip rule": "skip", "Skip": "skip"}

var modelHead = regexp.MustCompile(`^\| (\d+)\.(\d+) .* \| Step model: `)

// boardModels gives the step model tables of chapters from to to: step id, then field, then the row's lines.
func boardModels(t *testing.T, text string, from, to int) map[string]map[string][]string {
	t.Helper()
	out := map[string]map[string][]string{}
	var cur map[string][]string
	for _, l := range strings.Split(text, "\n") {
		if m := modelHead.FindStringSubmatch(l); m != nil {
			cur = nil
			if n, _ := strconv.Atoi(m[1]); n >= from && n <= to {
				cur = map[string][]string{}
				out[m[1]+"."+m[2]] = cur
			}
			continue
		}
		if cur == nil || !strings.HasPrefix(l, "| ") || strings.HasPrefix(l, "|---") {
			if !strings.HasPrefix(l, "|") {
				cur = nil
			}
			continue
		}
		cells := strings.Split(strings.Trim(l, "| "), " | ")
		if len(cells) != 2 {
			t.Fatalf("row %q has %d cells", l, len(cells))
		}
		f, ok := rowField[cells[0]]
		if !ok {
			t.Fatalf("unknown row %q", cells[0])
		}
		cur[f] = lines(cells[1])
	}
	return out
}

// noName are the lines of the board that name a card, a page or a file which another project has not, and what they say here: each name
// that is left has its text (TestEachMethodHasItsText).
var noName = map[string]string{
	"2. Route it (agent): a choice for the person -> a question, with the options and a recommendation. Also: a gap in an earlier chapter -> a change request (story 3.2). Also: a test defect -> a finding on the package, with the evidence": "2. Route it (agent): a choice for the person -> a question, with the options and a recommendation. Also: a gap in an earlier chapter -> a change request. Also: a test defect -> a finding on the package, with the evidence",
	"1. Black box: SE's overall function with its boundary flows":                                                     "1. Black box: the overall function of the product with its boundary flows",
	"Old systems: quack, kern, old SE":                                                                                "Old systems: what the project or its people had before",
	"Web search and researcher workers: as many in parallel as the configuration allows (C3 allows one today)":        "Web search and researcher workers: as many in parallel as the configuration allows",
	"1. Write the decision note (SE decision skill): current situation, the problem, what others do, then the matrix": "1. Write the decision note: current situation, the problem, what others do, then the matrix",
	"7. Feasibility is no criterion: a candidate shown infeasible is vetoed, with the reason. A veto looks ahead: where an option of another line fits in the box and removes the cause, the candidate is not vetoed. A format that a chosen outside tool forces comes with the tool (C10) and vetoes nothing. A candidate that can win and is in doubt goes to 5.2": "7. Feasibility is no criterion: a candidate shown infeasible is vetoed, with the reason. A veto looks ahead: where an option of another line fits in the box and removes the cause, the candidate is not vetoed. A format that a chosen outside tool forces comes with the tool and vetoes nothing. A candidate that can win and is in doubt goes to 5.2",
	"SE decision skill: note form, checklist, rules dec-001 to dec-010":                                                        "The form of the note: the situation, the problem, what others do, the matrix, the choice and what would change it",
	"obs `pugh` fence and engine: marks, gates, vetoes, sensitivity, weak spots. Seeded: the same note gives the same verdict": "The matrix of SE (template pugh) computes the sums from weights and marks: the same note gives the same verdict",
	"The facet engine (`ch5/i2/facets.py`): best option per facet, fit check, close facets":                                    "For each facet: its best option, whether it fits the others, and which facets are close",
	"6. Back to 5.1: a mark becomes a measured value or cites the spike; a refuted feasibility vetoes the candidate. The engine decides again. Still close, with nothing cheap left to test: the person decides, with a tripwire (dec-007)": "6. Back to 5.1: a mark becomes a measured value or cites the spike; a refuted feasibility vetoes the candidate. The engine decides again. Still close, with nothing cheap left to test: the person decides, with a tripwire",
	"4. Rate each record as a RAID entry: impact if it proves wrong, and how likely that is. A high one gets a tripwire and a fallback (dec-007)":                                                                                           "4. Rate each record as a RAID entry: impact if it proves wrong, and how likely that is. A high one gets a tripwire and a fallback",
	"Tools: trace count; the trace view's V shows how much of each level reaches the next":                                                                                                                                                  "Tools: `se check --trace` names what reaches the next level and what does not",
	"quackitect: the example format (`spec/design_output/examples.md`)":                                                                                                                                                                     "The form of an example: what one does, and what one must see",
	"5. Record: each design change with its reason (`ch5/i2/records.md`); each requirement change on the board":                                                                                                                             "5. Record: each design change with its reason, beside the decision records; each requirement change in chapter 3",
	"quackitect's examples and their runner; its filter language":                                                                                                                                                                           "Examples that a test can run",
	"The design changes (`ch5/i2/records.md`, \"Changes after 5.4\")":                                                                                                                                                                       "The design changes since the decision records",
	"5.5: the interfaces (`ch5/i2/elements/interfaces.md`), the elements, the element DSM":                                                                                                                                                  "5.5: the interfaces, the elements, the element DSM",
	"quackitect: the wiring (`spec/rationales/modules-stay-local.md`)":                                                                                                                                                                      "The rule that each module states only things about itself",
	"2. Message types (agent): owner, version, fields, errors and examples, written from the readers' side; the schema in CUE (DEC-8a)":                                                                                                     "2. Message types (agent): owner, version, fields, errors and examples, written from the readers' side; the schema in the form that the project uses",
	"`prelim/`: the preliminary packages, their design inputs and the reuse index":                                                                                                                                                          "What exists already: earlier packages, their design inputs and what can be used again",
	"2. Mark trivial: boilerplate packages that meet the person nowhere and use only fixed contracts (F56.g). They go from the plan to the merge under the plan bless, with no review of their own":                                         "2. Mark trivial: boilerplate packages that meet the person nowhere and use only fixed contracts. They go from the plan to the merge under the plan bless, with no review of their own",
	"3. Prepare: each card gives its worker what it needs to start at once. That is: the inputs with their links, the references and what to look for in them, and the open points it inherits. The design input is not written here: a worker writes it in the loop (F56), so the build starts early": "3. Prepare: each card gives its worker what it needs to start at once. That is: the inputs with their links, the references and what to look for in them, and the open points it inherits. The design input is not written here: a worker writes it in the loop, so the build starts early",
	"`prelim/plan.yaml`":                         "The plan, as a file that a tool can read",
	"Tools: the trace (`ch5/i2/fit/trace56.py`)": "Tools: `se check --trace`",
	"The projection against the deadline (F58.b); the baseline of the progress map": "The projection against the deadline; the baseline of the progress map",
	"Tools: `ch6/i2/plan67.py`":                "Tools: a check that the order of the plan has no loop",
	"Flow direction (`ch8/flow-direction.md`)": "The order of the work: what others wait for comes first",
	"3. Merge (tool, DEC26): merge the package onto main, run the affected tests on the merged result, push the tested commit": "3. Merge: merge the package onto main, run the affected tests on the merged result, push the tested commit",
	"A bless binds to the output's hash (DEC21)":        "A yes holds for the text that was read: a later change needs a new one",
	"Change requests and feed forward (story 3.2, F37)": "Change requests and feed forward",
	"Story 10":          "",
	"Stories 10 and 12": "",
	`Method card: Function structure (Methods page)`:                                                                      "Methods: function structure, clustering a structure",
	`Method cards: Decision model, Prioritization (Methods page)`:                                                         "Methods: decision model, prioritization",
	`Method cards for the seven finders (quack v3 has them)`:                                                              "The seven finders: the first point above says how each one searches",
	`Method card: Morphological box (Zwicky; Ritchey's cross-consistency)`:                                                "Method: morphological box",
	`Method card: Experiment (Methods page)`:                                                                              "Method: experiment",
	`Spike and tracer bullet (quack v3 has a card)`:                                                                       "Method: spike and tracer bullet",
	`SE decision skill: the record; quack v3 record-adrs: the back-check`:                                                 "A record names its rejected options and its requirement; a second look goes back from the design to the record",
	"Tools: decision DSM scoring (`ch5/i2/elements/dl55.py`); flow clustering to propose groups; quack's trace view":      "Tools, where the project has them: scoring of the decisions, and clustering of the flows to propose groups",
	`Method cards: Scoring a structure, DSM and DMM, Function structure, Clustering a structure, Trace view`:              "Methods: scoring a structure, DSM and DMM, function structure, clustering a structure",
	`ATAM (Kazman et al. 2000), light: scenarios, sensitivity and tradeoff points, risks; quack v3 evaluate-architecture`: "ATAM (Kazman et al. 2000), light: scenarios, sensitivity and tradeoff points, risks",
	`Quack v3 decompose-structure: the two trace paths (functions, design rules)`:                                         "Two paths of the trace: by the functions, and by the shared rules",
}

// lines splits a cell at <br> and drops a leading "- " (PS1.3 C3) and the full stop at the end.
func lines(cell string) []string {
	var out []string
	for _, s := range strings.Split(cell, "<br>") {
		l := bare(strings.TrimPrefix(strings.TrimSpace(s), "- "))
		if here, ok := noName[l]; ok && here == "" {
			continue // it names only a story of SE
		} else if ok {
			l = here
		}
		out = append(out, l)
	}
	return out
}

// bare gives the text with no full stop at its end: the export ends the items of a long list with one, the model
// does not, and both say the same.
func bare(s string) string { return strings.TrimSuffix(s, ".") }

// fields gives a step model's rows by field name.
func fields(m *process.StepModel) map[string][]string {
	out := map[string][]string{"suppliers": m.Suppliers, "inputs": m.Inputs, "process": m.Process,
		"outputs": m.Outputs, "customers": m.Customers, "enablers": m.Enablers, "why": m.Why}
	if m.Skip != nil {
		out["skip"] = m.Skip
	}
	for f, ls := range out {
		ls = slices.Clone(ls)
		for i := range ls {
			ls[i] = bare(ls[i])
		}
		out[f] = ls
	}
	return out
}

// P-1 (the card): every step of chapters 1 to 4 resolves, with the board's id and name, and no use is left over.
func TestChapters1to4Resolve(t *testing.T) {
	uses := chapters1to4(t)
	steps, kickoffs := boardSteps(t, export(t))
	if len(steps) == 0 || len(kickoffs) != 4 {
		t.Fatalf("the export gave %d steps and kickoffs %v", len(steps), kickoffs)
	}
	for _, c := range kickoffs {
		steps = append(steps, boardStep{strconv.Itoa(c) + ".0", "Kickoff"})
	}
	got := map[string]string{}
	for _, u := range uses {
		got[u.ID] = u.Name
	}
	for _, s := range steps {
		name, ok := got[s.id]
		if !ok || name != s.name {
			t.Errorf("step %s %q: use gives %q (found %v)", s.id, s.name, name, ok)
		}
		delete(got, s.id)
	}
	if len(got) > 0 {
		t.Errorf("uses not on the board: %v", got)
	}
}

// P-2 (the card): each row of each step model table is, line by line, in exactly one use's step model.
func TestStepModelRowsInOneStep(t *testing.T) {
	uses := chapters1to4(t)
	tables := boardModels(t, export(t), 1, 4)
	for id, rows := range tables {
		for f, want := range rows {
			var in []string
			for _, u := range uses {
				if u.Model != nil && reflect.DeepEqual(fields(u.Model)[f], want) {
					in = append(in, u.ID)
				}
			}
			if !reflect.DeepEqual(in, []string{id}) {
				t.Errorf("row %s of %s is in uses %v, want only %s", f, id, in, id)
			}
		}
	}
	for _, u := range uses {
		if u.Model == nil {
			continue
		}
		rows, ok := tables[u.ID]
		if len(tables) > 0 && !ok && u.ID[0] >= '4' { // the board has no table for a step of chapters 1 to 3
			t.Errorf("use %s has a step model the export lacks", u.ID)
		}
		if ok && len(fields(u.Model)) != len(rows) {
			t.Errorf("use %s has %d rows, the export %d", u.ID, len(fields(u.Model)), len(rows))
		}
	}
}

// P-3 (F43): the kickoff is defined once and used per chapter with its own folder and tag.
func TestKickoffDefinedOnce(t *testing.T) {
	var hashes []string
	for _, u := range chapters1to4(t) {
		if u.Name != "Kickoff" {
			continue
		}
		n := strings.TrimSuffix(u.ID, ".0")
		if u.Step != "Kickoff" || !reflect.DeepEqual(u.Owns, []string{"ch" + n + "/kickoff/"}) ||
			!slices.Contains(u.Tags, "chapter-"+n) {
			t.Errorf("kickoff %s: step %q, owns %v, tags %v", u.ID, u.Step, u.Owns, u.Tags)
		}
		hashes = append(hashes, u.DefHash)
	}
	if len(hashes) != 4 || len(slices.Compact(slices.Clone(hashes))) != 1 {
		t.Fatalf("kickoff definition hashes = %v, want four equal", hashes)
	}
}

var supplierStep = regexp.MustCompile(`^(\d+\.\d+)[: ]`)

// P-4: each supplier of a step model that names a step is an input of the step.
func TestSuppliersAreInputs(t *testing.T) {
	n := 0
	for _, u := range chapters1to4(t) {
		if u.Model == nil {
			continue
		}
		for _, s := range u.Model.Suppliers {
			if m := supplierStep.FindStringSubmatch(s); m != nil {
				n++
				if !slices.Contains(u.Inputs, m[1]) {
					t.Errorf("%s: supplier %q is not an input %v", u.ID, s, u.Inputs)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no supplier names a step")
	}
}

// P-5: no owned path of one use lies in another use's owned path, so a checkpoint knows its step.
func TestOwnsDisjoint(t *testing.T) {
	uses := chapters1to4(t)
	if len(uses) == 0 {
		t.Fatal("no uses")
	}
	for _, a := range uses {
		if len(a.Owns) == 0 {
			t.Errorf("%s owns nothing", a.ID)
		}
		for _, b := range uses {
			for _, pa := range a.Owns {
				for _, pb := range b.Owns {
					if a.ID != b.ID && strings.HasPrefix(pa, pb) {
						t.Errorf("%s owns %s, inside %s's %s", a.ID, pa, b.ID, pb)
					}
				}
			}
		}
	}
}

// named is a step that a line of a step model names, by its number and its name: "1.3 Delta: the distance".
var named = regexp.MustCompile(`^(?:Step )?(\d+\.\d+)(?: ([^:]+))?(?:$|: )`)

// Each step of chapters 1 to 3 says how it is done, as those of chapters 4 to 7 do; the kickoff has its goals alone. A step
// that a line names is there, under that name.
func TestChapters1to3SayHow(t *testing.T) {
	m, fds := process.Installed(process.Full) // with what each output must hold
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	names := map[string]string{}
	for _, u := range m.Uses() {
		names[u.ID] = u.Name
	}
	seen := 0
	order := map[string]int{}
	for i, u := range m.Uses() {
		order[u.ID] = i
	}
	checked := 0
	for _, u := range m.Uses() {
		if u.ID[0] > '3' || u.Model == nil && (u.Kind == "gate" || strings.HasSuffix(u.ID, ".0") || slices.Contains(u.Tags, "gate-prep")) {
			continue
		}
		if u.Model == nil {
			t.Errorf("%s says nothing of how it is done", u.ID)
			continue
		}
		// the program refuses an output that lacks one of these, so the guidance names each
		outputs, skip := strings.Join(u.Model.Outputs, "\n"), false
		for _, h := range u.Holds {
			var want []string
			for _, x := range h.Sections {
				want = append(want, x.Name)
			}
			if h.Items != nil {
				want = append(want, h.Items.Prefix+"1")
				for _, x := range h.Items.Labels {
					want = append(want, x.Name)
				}
			}
			checked += len(want)
			for _, w := range want {
				if !strings.Contains(outputs, w) {
					t.Errorf("%s: its outputs do not name %q, which the program asks for", u.ID, w)
				}
			}
			skip = skip || h.Skip
		}
		if skip != (len(u.Model.Skip) > 0) {
			t.Errorf("%s: a line for a skip %v, and the program allows one %v", u.ID, len(u.Model.Skip) > 0, skip)
		}
		for i, l := range slices.Concat(u.Model.Suppliers, u.Model.Customers) {
			at := named.FindStringSubmatch(l)
			if at == nil {
				continue
			}
			seen++
			if name, ok := names[at[1]]; !ok || at[2] != "" && at[2] != name {
				t.Errorf("%s names %q; step %s is %q", u.ID, l, at[1], name)
			}
			if supplier := i < len(u.Model.Suppliers); supplier != (order[at[1]] < order[u.ID]) {
				t.Errorf("%s: %q is on the wrong side: a supplier comes before the step, a customer after it", u.ID, l)
			}
		}
	}
	if checked < 32 {
		t.Errorf("only %d parts of the outputs were compared", checked)
	}
	if seen < 60 {
		t.Errorf("only %d lines name a step", seen)
	}
}
