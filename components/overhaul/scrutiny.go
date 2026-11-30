// se:template se/go-package 1.0.0

package overhaul

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"se/components/template"
)

// The overhaul's scrutiny facts: the tests, the doors and the files over the bound, the facts its
// questions on tests and long files are answered from (templates/overhaul-questions.md).

// QuestionsTemplate is the overhaul's own questions.
const QuestionsTemplate = "overhaul-questions"

// questionFact is what one question is answered from: the facts it names, as the JSON fields of
// Facts, or why judgment alone answers it.
type questionFact struct {
	facts    []string
	judgment string
}

// QuestionFacts names, for every question of the overhaul's own, the facts it is answered from or
// why judgment alone answers it: a question with neither fails `se overhaul facts`, so no question
// the overhaul asks goes without what the checkout can count.
var QuestionFacts = map[string]questionFact{
	"voice_style":       {judgment: "the voice is read, not counted; the docs build's lints hold what can be counted"},
	"best_method":       {judgment: "a method is weighed against the best one known outside, which the checkout does not hold"},
	"guidance_drift":    {facts: []string{"unnamed"}},
	"file_earns_place":  {facts: []string{"unreached", "untouched", "sizes"}},
	"design_pattern":    {facts: []string{"duplicates", "near", "long_functions", "long_parameters"}},
	"outside_world":     {judgment: "the outside world is outside the checkout"},
	"doors":             {facts: []string{"doors"}},
	"door_tests":        {facts: []string{"doors", "spawn_marks"}},
	"superfluous_tests": {facts: []string{"repeats", "broad_lines"}},
	"slowest_tests":     {facts: []string{"slow"}},
	"long_files":        {facts: []string{"long_file_jobs"}},
}

// Question is one question of the overhaul's own: its field and its heading.
type Question struct {
	Name, Heading string
}

// Questions are the overhaul's own questions as SE's checkout at se holds them.
func Questions(se string) ([]Question, error) {
	catalog, err := template.CatalogAt(se, template.SERepository, se)
	if err != nil {
		return nil, err
	}
	t, ok := catalog[QuestionsTemplate]
	if !ok {
		return nil, fmt.Errorf("SE's checkout %s holds no template %s", se, QuestionsTemplate)
	}
	var found []Question
	for _, field := range template.Show(t, 2).Fields {
		found = append(found, Question{field.Name, field.Heading})
	}
	return found, nil
}

// questionFactProblems is what keeps each question field from naming its facts: a question with no
// entry, an entry for no question, a fact not among the known ones, and a judgment with no reason;
// none where every question names its facts or why judgment alone answers it.
func questionFactProblems(fields []string, known map[string]bool, facts map[string]questionFact) []string {
	var problems []string
	asked := map[string]bool{}
	for _, name := range fields {
		asked[name] = true
		if _, ok := facts[name]; !ok {
			problems = append(problems, fmt.Sprintf("%s: the question names no fact; add QuestionFacts[%q] in "+
				"components/overhaul/scrutiny.go, the facts it is answered from or why judgment alone answers it", name, name))
		}
	}
	for _, name := range sortedKeys(facts) {
		if !asked[name] {
			problems = append(problems, fmt.Sprintf("QuestionFacts[%q]: no question of %s; remove the entry", name, QuestionsTemplate))
		}
	}
	for _, name := range sortedKeys(facts) {
		named := facts[name]
		switch {
		case named.facts == nil && strings.TrimSpace(named.judgment) == "":
			if named.judgment != "" {
				problems = append(problems, fmt.Sprintf("QuestionFacts[%q]: a judgment names its reason", name))
			} else {
				problems = append(problems, fmt.Sprintf("QuestionFacts[%q]: names no fact", name))
			}
		case named.facts != nil && len(named.facts) == 0:
			problems = append(problems, fmt.Sprintf("QuestionFacts[%q]: names no fact", name))
		default:
			for _, fact := range named.facts {
				if !known[fact] {
					problems = append(problems, fmt.Sprintf("QuestionFacts[%q]: %s is no field of the overhaul's Facts", name, fact))
				}
			}
		}
	}
	return problems
}

// factsBehind is what QuestionFacts names for a question: its facts, or its judgment's reason.
func factsBehind(name string) string {
	named := QuestionFacts[name]
	if named.facts == nil {
		return "judgment: " + named.judgment
	}
	return strings.Join(named.facts, ", ")
}

// bfs visits the node and every node below it breadth first, as Python's ast.walk does.
func (p pyNode) bfs(visit func(pyNode)) {
	queue := []pyNode{p}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		visit(node)
		children, _ := node.children()
		for _, child := range children {
			if child.n.IsNamed() {
				queue = append(queue, child)
			}
		}
	}
}

// commandRoots are the names each command's code starts from, by the command's words, in the order
// a breadth-first walk meets them, as a script dispatches it: the registry's
// `@command("name", ..., parent=GROUP)` on a function; argparse's `<parser> = ....add_parser("name")`
// with `<parser>.set_defaults(<key>=<handler>)`; a dict literal from command names to handlers; and
// an `if args.command == "name":` branch. A parser is a name it is assigned to, or the `add_parser`
// call `set_defaults` is chained on.
func commandRoots(tree pyTree) ([]string, map[string]map[string]bool) {
	if !tree.ok {
		return nil, map[string]map[string]bool{}
	}
	groups, parsers := map[string]string{}, map[string]string{}
	tree.root.bfs(func(node pyNode) {
		if node.kind() != "assignment" {
			return
		}
		value, target := node.field("right"), node.field("left")
		if !value.ok() || value.kind() != "call" || target.kind() != "identifier" {
			return
		}
		word, ok := value.firstString()
		if !ok {
			return
		}
		switch value.callee() {
		case "command_group":
			groups[target.text()] = word
		case "add_parser":
			parsers[target.text()] = word
		}
	})
	commands := map[string]bool{}
	for _, word := range parsers {
		commands[word] = true
	}
	found := map[string]map[string]bool{}
	var order []string
	add := func(word string, names map[string]bool) {
		if found[word] == nil {
			found[word] = map[string]bool{}
			order = append(order, word)
		}
		for name := range names {
			found[word][name] = true
		}
	}
	tree.root.bfs(func(node pyNode) {
		switch node.kind() {
		case "decorated_definition":
			definition, decorators := node.definition()
			if !definition.isFunction() {
				return
			}
			for _, decorator := range decorators {
				for _, call := range decorator.named() {
					if call.kind() != "call" || call.field("function").kind() != "identifier" || call.callee() != "command" {
						continue
					}
					word, ok := call.firstString()
					if !ok {
						continue
					}
					words := []string{word}
					_, keywords := call.arguments()
					if parent, ok := keywords["parent"]; ok && parent.kind() == "identifier" {
						if group, ok := groups[parent.text()]; ok {
							words = []string{group, word}
						}
					}
					add(strings.Join(words, " "), map[string]bool{definition.field("name").text(): true})
				}
			}
		case "call":
			function := node.field("function")
			if function.kind() != "attribute" || function.field("attribute").text() != "set_defaults" {
				return
			}
			owner := function.field("object")
			word := ""
			if owner.kind() == "identifier" {
				word = parsers[owner.text()]
			} else if owner.kind() == "call" && owner.field("function").kind() == "attribute" && owner.callee() == "add_parser" {
				word, _ = owner.firstString()
			}
			if word != "" {
				_, keywords := node.arguments()
				var values []pyNode
				for _, key := range sortedKeys(keywords) {
					values = append(values, keywords[key])
				}
				add(word, namesOf(values...))
			}
		case "dictionary":
			for _, item := range node.named() {
				if item.kind() != "pair" {
					continue
				}
				word, ok := item.field("key").str()
				value := item.field("value")
				if ok && commands[word] && (value.kind() == "identifier" || value.kind() == "attribute" || value.kind() == "lambda") {
					add(word, namesOf(value))
				}
			}
		case "if_statement":
			condition := node.field("condition")
			if condition.kind() != "comparison_operator" {
				return
			}
			parts := condition.named()
			children, _ := condition.children()
			operators := 0
			equal := false
			for _, child := range children {
				if !child.n.IsNamed() {
					operators++
					equal = child.text() == "=="
				}
			}
			if operators != 1 || !equal || len(parts) != 2 || parts[0].kind() != "attribute" ||
				parts[0].field("attribute").text() != "command" {
				return
			}
			if word, ok := parts[1].str(); ok {
				add(word, namesOf(node.field("consequence")))
			}
		}
	})
	return order, found
}

// Job is one job of a file over the bound: its name, how many commands it holds and its lines.
type Job struct {
	Job      string `json:"job"`
	Commands int    `json:"commands"`
	Lines    int    `json:"lines"`
}

// scriptJobs are a script's top-level lines per job: per component where its commands attach as
// more than one, else per command, each the lines of the functions and classes only that job's
// handlers reach; then those more than one job reaches (`shared`) and those none reaches
// (`no command`).
func scriptJobs(file string, tree pyTree, components map[string][]string, order []string) []Job {
	every, _ := pythonDefinitions(file, tree)
	commandOrder, roots := commandRoots(tree)
	type job struct {
		name     string
		commands []string
	}
	var jobs []job
	if len(components) > 1 {
		for _, name := range order {
			jobs = append(jobs, job{name, components[name]})
		}
	} else {
		for _, name := range order {
			for _, command := range components[name] {
				jobs = append(jobs, job{command, []string{command}})
			}
		}
	}
	if len(jobs) == 0 {
		for _, command := range commandOrder {
			jobs = append(jobs, job{command, []string{command}})
		}
	}
	owners := map[*definition]map[string]bool{}
	for _, j := range jobs {
		start := map[string]bool{}
		for _, command := range j.commands {
			for name := range roots[command] {
				start[name] = true
			}
		}
		for d := range reachedFrom(every, start) {
			if owners[d] == nil {
				owners[d] = map[string]bool{}
			}
			owners[d][j.name] = true
		}
	}
	lines := map[string]int{}
	for _, d := range every {
		if d.kind == "method" {
			continue
		}
		key := "no command"
		switch held := owners[d]; {
		case len(held) == 1:
			for name := range held {
				key = name
			}
		case len(held) > 1:
			key = "shared"
		}
		lines[key] += d.end - d.line + 1
	}
	rows := []Job{}
	for _, j := range jobs {
		rows = append(rows, Job{j.name, len(j.commands), lines[j.name]})
	}
	for _, key := range []string{"shared", "no command"} {
		if lines[key] > 0 {
			rows = append(rows, Job{key, 0, lines[key]})
		}
	}
	return rows
}

// markdownJobs are a Markdown file's lines per `## ` section, the top longest first: its jobs, as
// its headings name them.
func markdownJobs(text string, top int) []Job {
	rows := []Job{}
	for _, line := range splitLines(text) {
		if strings.HasPrefix(line, "## ") {
			rows = append(rows, Job{Job: strings.TrimSpace(line[3:])})
		}
		if len(rows) > 0 {
			rows[len(rows)-1].Lines++
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Lines != rows[j].Lines {
			return rows[i].Lines > rows[j].Lines
		}
		return rows[i].Job < rows[j].Job
	})
	if len(rows) > top {
		rows = rows[:top]
	}
	return rows
}

// FileJobs is one file over the bound with its lines, its stated reason, its commands by component
// and its lines per job.
type FileJobs struct {
	At         string              `json:"at"`
	Lines      int                 `json:"lines"`
	Reason     string              `json:"reason"`
	Components map[string][]string `json:"components"`
	Jobs       []Job               `json:"jobs"`
}

// fileJobs are every file over the bound, the longest first, with its jobs: a script's by what its
// commands reach, a Markdown file's by section.
func fileJobs(c *Checkout, code *codeModel) []FileJobs {
	rows := []FileJobs{}
	for _, long := range c.Long {
		components := c.Components[long.At]
		if components == nil {
			components = map[string][]string{}
		}
		order := c.componentOrder(long.At)
		jobs := []Job{}
		if tree, ok := code.python[long.At]; ok {
			jobs = scriptJobs(long.At, tree, components, order)
		} else if strings.HasSuffix(long.At, ".md") {
			jobs = markdownJobs(readText(c.Root, long.At), Top)
		}
		rows = append(rows, FileJobs{At: long.At, Lines: long.Lines, Reason: long.Reason, Components: components,
			Jobs: jobs})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Lines != rows[j].Lines {
			return rows[i].Lines > rows[j].Lines
		}
		return rows[i].At < rows[j].At
	})
	return rows
}

// componentOrder is the order a script's components come in: their declarations' folders sorted.
func (c *Checkout) componentOrder(file string) []string {
	return sortedKeys(c.Components[file])
}

// SpawnMark is one kind of spawn mark with how many marks and the files that hold them.
type SpawnMark struct {
	Kind  string   `json:"kind"`
	Marks int      `json:"marks"`
	Files []string `json:"files"`
}

// spawnMark is `@pytest.mark.spawns("<kind>: <why>")` (scripts/spawn_guard.py): its kind is the
// words before the colon.
var spawnMark = regexp.MustCompile(`mark\.spawns\(\s*"([a-z][a-z ]*):`)

// spawnMarks are the tests' spawn marks by kind (`contract`, `entry`, `shell`, ...): the tests
// that start a real process, by why.
func spawnMarks(tests map[string]string) []SpawnMark {
	kinds := map[string]map[string]int{}
	for file, source := range tests {
		for _, match := range spawnMark.FindAllStringSubmatch(source, -1) {
			kind := strings.TrimSpace(match[1])
			if kinds[kind] == nil {
				kinds[kind] = map[string]int{}
			}
			kinds[kind][file]++
		}
	}
	rows := []SpawnMark{}
	for kind, files := range kinds {
		row := SpawnMark{Kind: kind, Files: sortedKeys(files)}
		for _, count := range files {
			row.Marks += count
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Marks != rows[j].Marks {
			return rows[i].Marks > rows[j].Marks
		}
		return rows[i].Kind < rows[j].Kind
	})
	return rows
}
