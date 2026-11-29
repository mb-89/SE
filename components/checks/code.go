package checks

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// The checks over the scanned code, read through Python's facts and Go's lines: git-door, doors,
// template-engine, spot and fixed-count.

// GitLines are the lines of the file name that start a git subprocess: a command list that starts
// with "git" (not one announced with `reading`), a command string that does, or Go's exec.Command
// of "git".
func GitLines(source *Source, name string) []int {
	var lines []int
	if strings.HasSuffix(name, ".go") {
		for i, line := range splitLines(source.Texts[name]) {
			if goGit.MatchString(line) {
				lines = append(lines, i+1)
			}
		}
		return lines
	}
	for _, f := range source.Facts[name] {
		if (f.Kind == "head" && f.Value == "git") || (f.Kind == "run" && strings.HasPrefix(f.Value, "git ")) {
			lines = append(lines, f.Line)
		}
	}
	sort.Ints(lines)
	return lines
}

func (h *Hygiene) gitDoor(allowed map[string]Allowance) ([]string, error) {
	source, err := h.Source()
	if err != nil {
		return nil, err
	}
	counts := map[string][]int{}
	var order []string
	for _, name := range source.Paths {
		if _, read := source.Texts[name]; !read || contains(GitDoor, name) {
			continue
		}
		if lines := GitLines(source, name); len(lines) > 0 {
			counts[name] = lines
			order = append(order, name)
		}
	}
	var found []string
	for _, name := range order {
		lines, limit := counts[name], allowed[name].Count
		if len(lines) > limit {
			found = append(found, fmt.Sprintf("%s:%d: %d git subprocess(es) outside the door, %d allowed; run git through scripts/git_door.py (tests: the fake_git_door fixture)", name, lines[0], len(lines), limit))
		}
	}
	for _, name := range sortedKeys(allowed) {
		if len(counts[name]) < allowed[name].Count {
			found = append(found, fmt.Sprintf("%s: %d git subprocess(es) outside the door, the allow list says %d; lower its entry (it may only shrink)", name, len(counts[name]), allowed[name].Count))
		}
	}
	return found, nil
}

// DoorsSkip is why the doors check cannot run on the checkout, or "" where it can.
func (h *Hygiene) DoorsSkip() string {
	paths, _ := filepath.Glob(filepath.Join(h.Root, "scripts", "doors", "*.toml"))
	if len(paths) == 0 {
		return "the checkout declares no door in scripts/doors"
	}
	return ""
}

func (h *Hygiene) doors() ([]string, error) {
	if h.DoorsSkip() != "" {
		return nil, nil
	}
	declarations, err := LoadDeclarations(filepath.Join(h.Root, "scripts", "doors"))
	if err != nil {
		return nil, couldNot("doors: %v", err)
	}
	source, err := h.Source()
	if err != nil {
		return nil, err
	}
	lines, refused := CheckDoors(*source, declarations, false)
	for _, line := range lines {
		if strings.HasPrefix(line, "warning: ") {
			h.Warn("doors: " + line)
		}
	}
	return refused, nil
}

func (h *Hygiene) pythonFiles(folders ...string) ([]string, *Source, error) {
	source, err := h.Source()
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for _, folder := range folders {
		for _, name := range source.Paths {
			first, _, _ := strings.Cut(name, "/")
			if _, parsed := source.Facts[name]; parsed && first == folder {
				names = append(names, name)
			}
		}
	}
	return names, source, nil
}

// TemplateEngineLines are the lines of the Python file name that import the Python template engine.
func TemplateEngineLines(facts []Fact) []int {
	seen := map[int]bool{}
	for _, f := range facts {
		if (f.Kind == "import" && f.Extra == "0" && contains(TemplateModules, f.Value)) ||
			(f.Kind == "arg0" && contains(TemplateLoaders, f.Value) && contains(TemplateModules, f.Extra)) {
			seen[f.Line] = true
		}
	}
	return sortedLines(seen)
}

func sortedLines(seen map[int]bool) []int {
	lines := make([]int, 0, len(seen))
	for line := range seen {
		lines = append(lines, line)
	}
	sort.Ints(lines)
	return lines
}

func (h *Hygiene) templateEngine() ([]string, error) {
	names, source, err := h.pythonFiles(Scanned...)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range names {
		if contains(TemplateEngine, name) {
			continue
		}
		for _, line := range TemplateEngineLines(source.Facts[name]) {
			found = append(found, fmt.Sprintf("%s:%d: imports the Python template engine; ask the Go engine through scripts/template_door.py", name, line))
		}
	}
	return found, nil
}

func (h *Hygiene) spot() ([]string, error) {
	names, source, err := h.pythonFiles("scripts")
	if err != nil {
		return nil, err
	}
	byCall := map[string]string{}
	for _, name := range sortedKeys(h.Facts) {
		for _, call := range h.Facts[name].Computes {
			byCall[call] = name
		}
	}
	var refused []string
	owners, warned := map[string]bool{}, map[string]bool{}
	for _, name := range names {
		for _, f := range source.Facts[name] {
			if f.Kind == "def" && (f.Extra == "function" || f.Extra == "top-function") {
				owners[name+":"+f.Value] = true
			}
		}
		for _, f := range source.Facts[name] {
			factName, ok := byCall[f.Value]
			if f.Kind != "dcall" || !ok || name+":"+f.Extra == h.Facts[factName].Owner {
				continue
			}
			fact := h.Facts[factName]
			finding := fmt.Sprintf("%s:%d: computes %s, %s, a second time (%s); call its owner %s instead (rule book gen-002)", name, f.Line, factName, fact.What, f.Value, fact.Owner)
			if fact.Level == levelWarn {
				h.Warn("spot: warning: " + finding)
				warned[factName] = true
			} else {
				refused = append(refused, finding)
			}
		}
	}
	for _, factName := range sortedKeys(h.Facts) {
		fact := h.Facts[factName]
		if fact.Level == levelWarn && !warned[factName] {
			refused = append(refused, factName+`: no second computation left at level warn: set its level to "error" in KnownFacts (components/checks/hygiene.go; rule book tst-007)`)
		}
		if !owners[fact.Owner] {
			refused = append(refused, fmt.Sprintf("%s: its owner %s is gone; name the function that computes it now in KnownFacts (components/checks/hygiene.go)", factName, fact.Owner))
		}
	}
	return refused, nil
}

// RegistryCountLines are the lines whose facts compare `len(<registry>)` with a whole-number
// literal: a registry is an UPPER_CASE name or attribute.
func RegistryCountLines(facts []Fact) []int {
	seen := map[int]bool{}
	for _, f := range facts {
		if f.Kind == "len" && registryName.MatchString(f.Value) {
			seen[f.Line] = true
		}
	}
	return sortedLines(seen)
}

func (h *Hygiene) fixedCount() ([]string, error) {
	names, source, err := h.pythonFiles("scripts", "tests")
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range names {
		for _, line := range RegistryCountLines(source.Facts[name]) {
			found = append(found, fmt.Sprintf("%s:%d: compares the length of a registry with a fixed number; derive the count from the registry itself (rule book tst-005)", name, line))
		}
	}
	return found, nil
}
