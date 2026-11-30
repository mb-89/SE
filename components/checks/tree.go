package checks

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	toml "github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
	"kern/v4/home"
)

// The checks of the tracked files themselves: binary, large, marker, neutral-home, readme,
// long-files and skill-lines.

func (h *Hygiene) binary(allowed map[string]string) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	binaries := map[string]bool{}
	for _, name := range files {
		data, err := os.ReadFile(h.file(name))
		if err == nil && isBinary(data) {
			binaries[name] = true
		}
	}
	var found []string
	for _, name := range sortedKeys(binaries) {
		if _, ok := allowed[name]; !ok {
			found = append(found, name+": a tracked binary file; git rm --cached it and ignore it, or allow it with a reason")
		}
	}
	for _, name := range sortedKeys(allowed) {
		if !binaries[name] {
			found = append(found, name+": allowed as binary but no tracked binary file; remove the entry")
		}
	}
	return found, nil
}

// fnmatch is Python's fnmatch.fnmatchcase: `*` matches across `/` too.
func fnmatch(pattern, name string) bool {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		case '[':
			end := strings.IndexByte(pattern[i+1:], ']')
			if end < 0 {
				b.WriteString(`\[`)
				continue
			}
			class := pattern[i+1 : i+1+end]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i += end + 1
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	return err == nil && re.MatchString(name)
}

func anyMatch(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if fnmatch(pattern, name) {
			return true
		}
	}
	return false
}

func (h *Hygiene) large(allowed map[string]string, limit int64) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	sizes, large := map[string]int64{}, map[string]bool{}
	for _, name := range files {
		if anyMatch(LargeReports, name) {
			continue
		}
		if info, err := os.Stat(h.file(name)); err == nil {
			sizes[name] = info.Size()
			if info.Size() > limit {
				large[name] = true
			}
		}
	}
	var found []string
	for _, name := range sortedKeys(large) {
		if _, ok := allowed[name]; !ok {
			found = append(found, fmt.Sprintf("%s: %d bytes, over %d; git rm --cached it and ignore it, split it, or allow it with a reason", name, sizes[name], limit))
		}
	}
	for _, name := range sortedKeys(allowed) {
		if !large[name] {
			found = append(found, fmt.Sprintf("%s: allowed as large but no tracked file over %d bytes; remove the entry", name, limit))
		}
	}
	return found, nil
}

func hasPrefix(name string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// text is a tracked file's text as Python reads it with errors replaced; ok is false for a binary
// file or one that cannot be read.
func (h *Hygiene) text(name string) (string, bool) {
	data, err := os.ReadFile(h.file(name))
	if err != nil || isBinary(data) {
		return "", false
	}
	return strings.ToValidUTF8(string(data), "�"), true
}

// eachTracked is what find answers of each tracked file that keep holds, in the tracked order.
func (h *Hygiene) eachTracked(keep func(name string) bool, find func(name string) []string) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range files {
		if keep(name) {
			found = append(found, find(name)...)
		}
	}
	return found, nil
}

// lineFindings are the findings of the text file name: each line hit holds, by its number, as say
// words it; none where the file is not text.
func (h *Hygiene) lineFindings(name string, hit func(line string) bool, say string) []string {
	text, ok := h.text(name)
	if !ok {
		return nil
	}
	var found []string
	for i, line := range splitLines(text) {
		if hit(line) {
			found = append(found, fmt.Sprintf("%s:%d: %s", name, i+1, say))
		}
	}
	return found
}

func (h *Hygiene) markers() ([]string, error) {
	return h.eachTracked(func(name string) bool { return hasPrefix(name, markedDir) }, func(name string) []string {
		return h.lineFindings(name, func(line string) bool { return marker.MatchString(line) && !issueRef.MatchString(line) },
			"names no issue; write the issue that owns it, #<n>")
	})
}

// HomeSkip is why the neutral-home check cannot run on the checkout, or "" where it can.
func (h *Hygiene) HomeSkip() string {
	if _, err := home.Of(h.context(), h.Root); err != nil {
		return err.Error()
	}
	return ""
}

func homeAllowed(name string, allowed map[string]string) (string, bool) {
	for _, entry := range sortedKeys(allowed) {
		if name == entry || (strings.HasSuffix(entry, "/") && strings.HasPrefix(name, entry)) {
			return entry, true
		}
	}
	return "", false
}

func (h *Hygiene) neutralHome(allowed map[string]string) ([]string, error) {
	where, err := home.Of(h.context(), h.Root)
	if err != nil {
		var none *home.NoHome
		if errors.As(err, &none) {
			return nil, nil
		}
		return nil, couldNot("neutral-home: %v", err)
	}
	return h.HomeFindings(allowed, where.Owner)
}

// HomeFindings are each line of a tracked text file outside allowed that names owner, by file and
// line, never the matched text; an entry of allowed that names no such file is refused.
func (h *Hygiene) HomeFindings(allowed map[string]string, owner string) ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	pattern := regexp.MustCompile(`(?i)(?:^|[^\w.-])` + regexp.QuoteMeta(owner) + `(?:$|[^\w-])`)
	var found []string
	used := map[string]bool{}
	for _, name := range files {
		text, ok := h.text(name)
		if !ok {
			continue
		}
		var hits []int
		for i, line := range splitLines(text) {
			if pattern.MatchString(line) {
				hits = append(hits, i+1)
			}
		}
		if len(hits) == 0 {
			continue
		}
		workflow := workflows.MatchString(name)
		if entry, ok := homeAllowed(name, allowed); ok && !workflow {
			used[entry] = true
			continue
		}
		remedy := "derive it from origin (scripts/se_home.py) or write a placeholder"
		if workflow {
			remedy = "call SE's workflows and actions as local copies, uses: ./.github/... (scripts/se_workflows.py)"
		}
		for _, number := range hits {
			found = append(found, fmt.Sprintf("%s:%d: names the origin's owner; %s", name, number, remedy))
		}
	}
	for _, entry := range sortedKeys(allowed) {
		if !used[entry] {
			found = append(found, entry+": allowed to name the origin's owner but names it nowhere; remove the entry")
		}
	}
	return found, nil
}

func (h *Hygiene) readme() ([]string, error) {
	if _, err := os.Stat(h.file("README.md")); err != nil {
		return []string{"README.md: missing; every project opens with its one-page README"}, nil
	}
	return h.script("readme", "readme.py", "check", "--root", h.Root)
}

// generatedGlob is a path glob of generated.yaml as a regular expression: `**` across folders, `*`
// and `?` within one (scripts/generated.py `glob`).
func generatedGlob(pattern string) *regexp.Regexp {
	var b strings.Builder
	for i := 0; i < len(pattern); {
		switch {
		case strings.HasPrefix(pattern[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 3
		case strings.HasPrefix(pattern[i:], "**"):
			b.WriteString(".*")
			i += 2
		case pattern[i] == '*':
			b.WriteString("[^/]*")
			i++
		case pattern[i] == '?':
			b.WriteString("[^/]")
			i++
		default:
			b.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
			i++
		}
	}
	return regexp.MustCompile("^" + b.String() + "$")
}

// generatedOutputs are the outputs generated.yaml declares, as patterns; none without it.
func (h *Hygiene) generatedOutputs() ([]*regexp.Regexp, error) {
	data, err := os.ReadFile(h.file("generated.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, couldNot("generated.yaml: %v", err)
	}
	var declared struct {
		Generators []struct {
			Outputs []string `yaml:"outputs"`
		} `yaml:"generators"`
	}
	if err := yaml.Unmarshal(data, &declared); err != nil {
		return nil, couldNot("generated.yaml: %v", err)
	}
	var patterns []*regexp.Regexp
	for _, generator := range declared.Generators {
		for _, output := range generator.Outputs {
			patterns = append(patterns, generatedGlob(output))
		}
	}
	return patterns, nil
}

// LongFiles are each tracked text file over limit lines with its line count; the outputs
// generated.yaml declares are left out, as their source states the reason.
func (h *Hygiene) LongFiles(limit int) (map[string]int, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	outputs, err := h.generatedOutputs()
	if err != nil {
		return nil, err
	}
	found := map[string]int{}
	for _, name := range files {
		generated := false
		for _, pattern := range outputs {
			if pattern.MatchString(name) {
				generated = true
				break
			}
		}
		if generated {
			continue
		}
		data, err := os.ReadFile(h.file(name))
		if err != nil || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		if count := len(splitLines(string(data))); count > limit {
			found[name] = count
		}
	}
	return found, nil
}

// LongReasons are se.toml's LongTable: each path or glob with the reason its files need more than
// LongLines lines.
func (h *Hygiene) LongReasons() (map[string]string, error) {
	data, err := os.ReadFile(h.file("se.toml"))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, couldNot("se.toml: %v", err)
	}
	var settings map[string]any
	if err := toml.Unmarshal(data, &settings); err != nil {
		return nil, couldNot("%s: %v", h.file("se.toml"), err)
	}
	table, ok := settings[LongTable]
	if !ok {
		return map[string]string{}, nil
	}
	entries, ok := table.(map[string]any)
	reasons := map[string]string{}
	for key, value := range entries {
		text, isText := value.(string)
		if !isText {
			ok = false
			break
		}
		reasons[key] = text
	}
	if !ok {
		return nil, couldNot("%s [%s]: each entry is a path or glob and its reason, a string", h.file("se.toml"), LongTable)
	}
	return reasons, nil
}

// LongFile is a tracked text file over a bound: its line count and the reason se.toml
// `[long_files]` states for it ("" for none).
type LongFile struct {
	Lines  int    `json:"lines"`
	Reason string `json:"reason"`
}

// LongFileFacts are the long-files check's facts: each tracked text file over limit lines with its
// line count and its reason, which `se long-files` prints and the overhaul's facts list.
func (h *Hygiene) LongFileFacts(limit int) (map[string]LongFile, error) {
	long, reasons, err := h.longWithReasons(limit)
	if err != nil {
		return nil, err
	}
	files := map[string]LongFile{}
	for name, lines := range long {
		files[name] = LongFile{lines, longReason(name, reasons)}
	}
	return files, nil
}

func longReason(name string, reasons map[string]string) string {
	if reason, ok := reasons[name]; ok {
		return strings.TrimSpace(reason)
	}
	for _, key := range sortedKeys(reasons) {
		if fnmatch(key, name) {
			return strings.TrimSpace(reasons[key])
		}
	}
	return ""
}

// longWithReasons are the files over limit lines with their line counts, and se.toml's reasons.
func (h *Hygiene) longWithReasons(limit int) (map[string]int, map[string]string, error) {
	long, err := h.LongFiles(limit)
	if err != nil {
		return nil, nil, err
	}
	reasons, err := h.LongReasons()
	return long, reasons, err
}

func (h *Hygiene) longFiles(limit int) ([]string, error) {
	long, reasons, err := h.longWithReasons(limit)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, name := range sortedKeys(long) {
		if longReason(name, reasons) == "" {
			found = append(found, fmt.Sprintf(`%s: %d lines, over %d; split it by job, or state in se.toml [%s] why it needs more ("%s" = "<its jobs and why they stay together>")`, name, long[name], limit, LongTable, name))
		}
	}
	for _, key := range sortedKeys(reasons) {
		named := false
		for name := range long {
			if key == name || fnmatch(key, name) {
				named = true
				break
			}
		}
		if !named {
			found = append(found, fmt.Sprintf("se.toml [%s] %s: names no tracked file over %d lines; remove the entry", LongTable, key, limit))
		}
	}
	return found, nil
}

// BodyLines are the lines of a Markdown file's body: its text after a leading `---` front matter
// block.
func BodyLines(text string) int {
	lines := splitLines(text)
	if len(lines) > 0 && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				return len(lines) - i - 1
			}
		}
	}
	return len(lines)
}

func (h *Hygiene) skillLines(limit int) ([]string, error) {
	return h.eachTracked(func(name string) bool { return anyMatch(SkillFiles, name) }, func(name string) []string {
		data, err := os.ReadFile(h.file(name))
		if err != nil {
			return nil
		}
		if count := BodyLines(string(data)); count > limit {
			return []string{fmt.Sprintf("%s: %d lines of body, over %d; keep the core every role reads and move each part read at one moment to a reference file one level below it (the guidance note discover-cheap-load-late)", name, count, limit)}
		}
		return nil
	})
}

// The check run-form: `uv run python` before a path that is not relative to SE's root, nor a bare
// file name or an option: SE's root as a placeholder (`<se>`, `{se}`, `%s`), an absolute or home
// path, a pattern, or a value a string literal ends before. A script's entry line (`env -S`) is not
// one. The words are spelled in halves, so this file names no old form itself.
const runForm = "uv run " + "python "

// runFormNext are the characters that, after runForm, start such a path or end the literal.
const runFormNext = "<{%/~.*$\"'"

// RunFormSkipped are the tracked files the check leaves out, by glob, each with its reason.
var RunFormSkipped = map[string]string{
	"docs/retro-*.md": "a retro's report records the commands as its run gave them",
}

// RunsInTheProject is whether line runs one of SE's scripts in the project's environment.
func RunsInTheProject(line string) bool {
	for at := 0; ; {
		i := strings.Index(line[at:], runForm)
		if i < 0 {
			return false
		}
		i += at
		end := i + len(runForm)
		entry := i >= 3 && line[i-3:i] == "-S "
		if !entry && (end == len(line) || strings.ContainsRune(runFormNext, rune(line[end]))) {
			return true
		}
		at = i + 1
	}
}

// RunForm is each line of a tracked text file outside skipped that runs one of SE's scripts in the
// project's environment, by file and line, naming the form to write.
func (h *Hygiene) RunForm(skipped map[string]string) ([]string, error) {
	return h.eachTracked(func(name string) bool { return !anyMatch(sortedKeys(skipped), name) }, func(name string) []string {
		return h.lineFindings(name, RunsInTheProject, "`uv run python` runs SE's script in the project's environment, which it syncs and writes into; write `uv run --no-project python` (scripts/se_script.py RUN)")
	})
}
