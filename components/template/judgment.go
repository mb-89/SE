package template

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The judgment checkers of the retro and the overhaul drafts (templates/retro-judgment.md,
// templates/overhaul-judgment.md): what keeps a draft's judged block from being complete, the
// block the JSON under its marker. scripts/retro.py and scripts/overhaul.py file the judged block
// and ask the engine for these findings through their adapters; the data each block holds
// (its findings, classes and matrix, its verdicts on the rule book) is theirs.

// Whens are the conditions an adapter's `when` names: the checker runs only where it holds for the
// value the body gives.
var Whens = map[string]func(any) bool{
	"retro:is_object": func(v any) bool { _, ok := v.(Object); return ok },
}

func init() {
	Checkers["retro:judgment_problems"] = func(v any, _ map[string]any) (any, error) { return retroJudgment(object(v)), nil }
	Checkers["overhaul:judgment_problems"] = func(v any, _ map[string]any) (any, error) { return overhaulJudgment(object(v)), nil }
}

var (
	retroLists         = []string{"findings", "classes", "went_well"}
	retroClassFields   = []string{"name", "cause", "fix", "home", "home_kind"}
	retroClassKeys     = []string{"status", "pattern", "limits", "mark"}
	retroHomes         = []string{"check", "refusal", "gate", "prefill", "checklist line", "command", "setting", "sentence"}
	retroFindingFields = []string{"title", "body", "class", "home", "controversial", "why", "check", "source", "others", "cells"}
	// RetroRuleChecks are scripts/retro.py RULE_CHECKS' names, in its order: the checks a retro
	// finding may name (tests/test_retro.py holds the two the same).
	RetroRuleChecks = []string{"work-issue", "check", "outside-pr", "field-report"}

	overhaulLists         = []string{"verdicts", "findings", "went_well"}
	overhaulVerdictFields = []string{"rule", "strays", "how"}
	overhaulStrays        = []string{"none", "slightly", "far"}
	overhaulLookedAt      = []string{"outside", "consistency", "rules", "retro", "speed", "mechanize", "removal"}
	overhaulFindingFields = []string{"title", "body", "rule", "place", "controversial", "why", "sources", "others"}
)

const (
	findingTitleWords = 5
	retroRuleBook     = "src/skills/work-model/references/rules.md"
	retroSESource     = "se"
	noEvidence        = "no evidence:"
	noneAnswer        = "none"
	overhaulNewRule   = "new"
)

func object(v any) Object {
	o, _ := v.(Object)
	return o
}

func judgedList(v any) ([]any, bool) {
	list, ok := v.([]any)
	return list, ok
}

// judgedUnknown is the first key of given, in sorted order, that fields does not name.
func judgedUnknown(given Object, fields ...[]string) string {
	var extra []string
	for _, key := range given.Keys() {
		known := false
		for _, names := range fields {
			known = known || in(key, names)
		}
		if !known {
			extra = append(extra, key)
		}
	}
	sort.Strings(extra)
	if len(extra) == 0 {
		return ""
	}
	return extra[0]
}

// findingBasics is a finding's name and what keeps its shared parts from being complete: a field
// fields does not name, a title of fewer than findingTitleWords words, no body.
func findingBasics(given Object, index int, fields []string) (string, []string) {
	title := pyWords(given.Value("title"))
	name := fmt.Sprintf("finding %d", index)
	if title != "" {
		name = fmt.Sprintf("finding %d (\"%s\")", index, title)
	}
	var problems []string
	if extra := judgedUnknown(given, fields); extra != "" {
		problems = append(problems, fmt.Sprintf("%s has the unknown field %s", name, extra))
	}
	if len(strings.Fields(title)) < findingTitleWords {
		problems = append(problems, fmt.Sprintf("%s needs a title of %d words or more that names the fix", name, findingTitleWords))
	}
	if pyWords(given.Value("body")) == "" {
		problems = append(problems, name+" has no body")
	}
	return name, problems
}

// classKeyProblems is what is wrong with a class's optional keys: a status that is no text, a
// pattern that is no regular expression, a mark that is no text, limits neither a text nor texts.
func classKeyProblems(given Object, name string) []string {
	var problems []string
	if value, ok := given.Get("status"); ok {
		if s, isText := value.(string); !isText || strip(s) == "" {
			problems = append(problems, name+": status is a text")
		}
	}
	if value, ok := given.Get("pattern"); ok {
		if s, isText := value.(string); !isText || s == "" {
			problems = append(problems, name+": pattern is a regular expression, as a text")
		} else if _, err := regexp.Compile(s); err != nil {
			problems = append(problems, fmt.Sprintf("%s: pattern is no regular expression (%v)", name, err))
		}
	}
	if value, ok := given.Get("mark"); ok {
		if s, isText := value.(string); !isText || strip(s) == "" {
			problems = append(problems, name+": mark is a text the fix leaves in its home")
		}
	}
	if value, ok := given.Get("limits"); ok {
		valid := false
		switch x := value.(type) {
		case string:
			valid = true
		case []any:
			valid = true
			for _, entry := range x {
				_, isText := entry.(string)
				valid = valid && isText
			}
		}
		if !valid {
			problems = append(problems, name+": limits is a text or a list of texts")
		}
	}
	return problems
}

// cellProblems is what keeps a block's matrix from being filled: a cell without an answer (an
// answer, `none` or `no evidence: <source>`), each named by its cell and what to read.
func cellProblems(block Object) []string {
	var problems []string
	matrix, _ := judgedList(block.Value("matrix"))
	for _, entry := range matrix {
		item, ok := entry.(Object)
		if !ok {
			problems = append(problems, "a cell of `matrix` is not an object")
			continue
		}
		answer := pyWords(item.Value("answer"))
		name := str(item.Value("cell"))
		if !truthy(item.Value("cell")) {
			name = str(item.Value("question")) + "/" + str(item.Value("chapter"))
		}
		if answer == "" {
			var sources []string
			read, _ := judgedList(item.Value("read"))
			for _, source := range read {
				if s, ok := source.(Object); ok {
					sources = append(sources, fmt.Sprintf("#%s (pull request #%s)", str(s.Value("issue")), str(s.Value("pull"))))
				}
			}
			what := strings.Join(sources, ", ")
			if what == "" {
				what = "its sources"
			}
			problems = append(problems, fmt.Sprintf("cell %s has no answer: read %s, their comments and transcripts and write its answer, `%s` or `%s <source>`", name, what, noneAnswer, noEvidence))
		} else if strings.HasPrefix(casefold(answer), noEvidence) && strip(answer[len(noEvidence):]) == "" {
			problems = append(problems, fmt.Sprintf("cell %s: `%s` names the source it lacks", name, noEvidence))
		}
	}
	return problems
}

// retroJudgment is scripts/retro.py's judgment of a retro draft's block: none where it is complete.
// judgedLists are the lists names of a judged block, and a problem for each that is not a list.
func judgedLists(block Object, names []string) (map[string][]any, []string) {
	problems := []string{}
	lists := map[string][]any{}
	for _, name := range names {
		list, ok := judgedList(block.Value(name))
		if !ok {
			problems = append(problems, fmt.Sprintf("`%s` is not a list", name))
		}
		lists[name] = list
	}
	return lists, problems
}

func retroJudgment(block Object) []string {
	lists, problems := judgedLists(block, retroLists)
	if len(problems) > 0 {
		return problems
	}
	classes := map[string]bool{}
	for index, entry := range lists["classes"] {
		given, ok := entry.(Object)
		if !ok {
			problems = append(problems, fmt.Sprintf("class %d is not an object with %s", index+1, strings.Join(retroClassFields, ", ")))
			continue
		}
		name := pyWords(given.Value("name"))
		if extra := judgedUnknown(given, retroClassFields, retroClassKeys); extra != "" {
			problems = append(problems, fmt.Sprintf("class %d has the unknown field %s", index+1, extra))
		}
		label := fmt.Sprintf("class %d", index+1)
		if name != "" {
			label = fmt.Sprintf("class \"%s\"", name)
		}
		problems = append(problems, classKeyProblems(given, label)...)
		if name == "" {
			problems = append(problems, fmt.Sprintf("class %d has no name", index+1))
		} else {
			for _, key := range []string{"cause", "fix", "home"} {
				if pyWords(given.Value(key)) == "" {
					problems = append(problems, fmt.Sprintf("class \"%s\" has no %s", name, key))
				}
			}
			if !in(pyWords(given.Value("home_kind")), retroHomes) {
				problems = append(problems, fmt.Sprintf("class \"%s\": home_kind is the first of the home order that holds: %s", name, strings.Join(retroHomes, ", ")))
			}
		}
		classes[name] = true
	}
	cells := map[string]bool{}
	matrix, _ := judgedList(block.Value("matrix"))
	for _, entry := range matrix {
		if item, ok := entry.(Object); ok {
			cells[str(item.Value("cell"))] = true
		}
	}
	recurred := map[string]bool{}
	if previous, ok := block.Value("previous").(Object); ok {
		findings, _ := judgedList(previous.Value("findings"))
		for _, entry := range findings {
			if item, ok := entry.(Object); ok && truthy(item.Value("recurred")) {
				recurred[str(item.Value("check"))] = true
			}
		}
	}
	for index, entry := range lists["findings"] {
		given, ok := entry.(Object)
		if !ok {
			problems = append(problems, fmt.Sprintf("finding %d is not an object with %s", index+1, strings.Join(retroFindingFields, ", ")))
			continue
		}
		name, found := findingBasics(given, index+1, retroFindingFields)
		problems = append(problems, found...)
		kind := pyWords(given.Value("class"))
		if kind == "" {
			problems = append(problems, name+" has no class")
		} else if !classes[kind] {
			problems = append(problems, fmt.Sprintf("%s names the class \"%s\", which `classes` does not", name, kind))
		}
		home := pyWords(given.Value("home"))
		if home == "" {
			problems = append(problems, name+" has no home: the file it changes")
		}
		controversial, isBool := any(false), true
		if value, given := given.Get("controversial"); given {
			controversial = value
			_, isBool = value.(bool)
		}
		if !isBool {
			problems = append(problems, name+": controversial is true or false")
		}
		if source, has := given.Get("source"); has && source != nil && source != retroSESource {
			problems = append(problems, fmt.Sprintf("%s: source is \"%s\" (SE's input) or left out", name, retroSESource))
		}
		if named, ok := judgedList(given.Value("cells")); !ok || len(named) == 0 {
			problems = append(problems, name+" names no cells: `cells` lists the matrix cells it rests on (`<question>/<chapter>`)")
		} else {
			for _, cell := range named {
				if !cells[str(cell)] {
					problems = append(problems, fmt.Sprintf("%s names the cell %s, which `matrix` does not hold", name, str(cell)))
					break
				}
			}
		}
		check := pyWords(given.Value("check"))
		if check != "" && !in(check, RetroRuleChecks) {
			problems = append(problems, fmt.Sprintf("%s names the check \"%s\", which is no rule check (%s)", name, check, strings.Join(RetroRuleChecks, ", ")))
		}
		switch {
		case home == retroRuleBook && controversial != true:
			problems = append(problems, name+" changes a rule (its home is the rule book), so it is controversial, with its why")
		case check != "" && recurred[check] && controversial != true:
			problems = append(problems, fmt.Sprintf("%s names the check \"%s\", which recurred after the previous retro's fix, so it is controversial, with its why", name, check))
		case controversial == true && pyWords(given.Value("why")) == "":
			problems = append(problems, name+" is controversial without a why")
		}
	}
	if !anyWords(lists["went_well"]) {
		problems = append(problems, "`went_well` is empty: record what went well")
	}
	return append(problems, cellProblems(block)...)
}

func anyWords(list []any) bool {
	for _, entry := range list {
		if pyWords(entry) != "" {
			return true
		}
	}
	return false
}

// overhaulJudgment is scripts/overhaul.py's judgment of an overhaul draft's block: none where it
// is complete.
func overhaulJudgment(block Object) []string {
	lists, problems := judgedLists(block, overhaulLists)
	if len(problems) > 0 {
		return problems
	}
	var rules []string
	declared, _ := judgedList(block.Value("rules"))
	for _, entry := range declared {
		if rule, ok := entry.(Object); ok {
			rules = append(rules, str(rule.Value("id")))
		}
	}
	judged := map[string]bool{}
	for index, entry := range lists["verdicts"] {
		given, ok := entry.(Object)
		if !ok {
			problems = append(problems, fmt.Sprintf("verdict %d is not an object with %s", index+1, strings.Join(overhaulVerdictFields, ", ")))
			continue
		}
		rule := pyWords(given.Value("rule"))
		name := fmt.Sprintf("verdict %d", index+1)
		if rule != "" {
			name = "the verdict on " + rule
		}
		if extra := judgedUnknown(given, overhaulVerdictFields); extra != "" {
			problems = append(problems, fmt.Sprintf("%s has the unknown field %s", name, extra))
		}
		switch {
		case !in(rule, rules) && rule != "":
			problems = append(problems, name+" names no rule of the book")
		case !in(rule, rules):
			problems = append(problems, name+" has no rule")
		case judged[rule]:
			problems = append(problems, rule+" has two verdicts")
		}
		judged[rule] = true
		if strays, ok := given.Value("strays").(string); !ok || !in(strays, overhaulStrays) {
			problems = append(problems, fmt.Sprintf("%s: strays is one of %s", name, strings.Join(overhaulStrays, ", ")))
		}
		if pyWords(given.Value("how")) == "" {
			problems = append(problems, name+" has no how")
		}
	}
	for _, rule := range rules {
		if !judged[rule] {
			problems = append(problems, rule+" has no verdict")
		}
	}
	if looked, ok := block.Value("looked_at").(Object); !ok {
		problems = append(problems, "`looked_at` is not an object with "+strings.Join(overhaulLookedAt, ", "))
	} else {
		var extra []string
		for _, part := range looked.Keys() {
			if !in(part, overhaulLookedAt) {
				extra = append(extra, part)
			}
		}
		sort.Strings(extra)
		for _, part := range extra {
			problems = append(problems, "`looked_at` has the unknown part "+part)
		}
		for _, part := range overhaulLookedAt {
			if pyWords(looked.Value(part)) == "" {
				problems = append(problems, fmt.Sprintf("`looked_at.%s` is empty (\"nothing to change\" is an answer)", part))
			}
		}
	}
	for index, entry := range lists["findings"] {
		given, ok := entry.(Object)
		if !ok {
			problems = append(problems, fmt.Sprintf("finding %d is not an object with %s", index+1, strings.Join(overhaulFindingFields, ", ")))
			continue
		}
		name, found := findingBasics(given, index+1, overhaulFindingFields)
		problems = append(problems, found...)
		rule := pyWords(given.Value("rule"))
		switch {
		case rule == "":
			problems = append(problems, fmt.Sprintf("%s has no rule: a rule's id, or %s", name, overhaulNewRule))
		case rule != overhaulNewRule && !in(rule, rules):
			problems = append(problems, fmt.Sprintf("%s names the rule \"%s\", which is not in the book", name, rule))
		}
		if pyWords(given.Value("place")) == "" {
			problems = append(problems, name+" has no place: the file it changes")
		}
		controversial, stated := given.Get("controversial")
		if !stated {
			controversial = false
		}
		if _, isBool := controversial.(bool); !isBool {
			problems = append(problems, name+": controversial is true or false")
		} else if controversial == true && pyWords(given.Value("why")) == "" {
			problems = append(problems, name+" is controversial without a why")
		}
		sources, has := given.Get("sources")
		if !has {
			sources = []any{}
		}
		list, isList := judgedList(sources)
		valid := isList
		for _, item := range list {
			valid = valid && pyWords(item) != ""
		}
		if !valid {
			problems = append(problems, name+": sources is a list of the places cited")
		}
	}
	if !anyWords(lists["went_well"]) {
		problems = append(problems, "`went_well` is empty: record what went well")
	}
	return problems
}
