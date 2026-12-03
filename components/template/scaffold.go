package template

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Code templates (docs/templates.md "Code templates"): a code template (`kind: code`) is an adapter
// without a checker of its own whose `lines` hold the shape of the files it claims (`applies.paths`
// with `file.write`, selected by its `marker_pattern`, the marker line it writes); the engine
// checks a claimed file by them as by any adapter's. Its body is the files Scaffold writes, each a
// `## <path>` heading followed by one fenced block, the file's text, a fence of more backticks
// where the text holds three; between them only blank lines (codeFiles).
//
// The paths and texts take the placeholders `{{name}}` (the file's stem or the folder's name),
// `{{ident}}` (it with `_` for each run of other characters), `{{package}}` (it without them),
// `{{folder}}` (the name of the folder that holds the file or folder written, such as an enum
// entry's enum),
// `{{says}}`, `{{template}}` (`<repository>/<name>`) and `{{version}}` (CodePlaceholders); any
// other is refused at load, as are fields, an unclosed fence and a file named twice.

// CodePlaceholders are a code template's placeholders, `{{<name>}}`, in its paths and files.
var CodePlaceholders = []string{"name", "ident", "package", "folder", "says", "template", "version"}

// ScaffoldCall is how a refusal names the scaffold: the se binary's verb.
const ScaffoldCall = "se template scaffold"

var (
	codePlaceholder = regexp.MustCompile(`\{\{([a-z]+)\}\}`)
	codeName        = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	codeHeading     = regexp.MustCompile(`^## +(\S.*?)[ \t]*$`)
	notIdent        = regexp.MustCompile(`[^0-9a-z]+`)
	notPackage      = regexp.MustCompile(`[^0-9a-z]`)
)

// codeFilesKey is where a code template note's data keeps its files.
const codeFilesKey = "\x00code"

// CodeFile is one file a code template scaffolds: its path (relative to the folder of a template
// of several files) and its text, placeholders unfilled.
type CodeFile struct {
	Path string
	Text string
}

// codeFiles reads a code template note's body: the files Scaffold writes.
func codeFiles(body, where string, first int) ([]CodeFile, error) {
	lines := strings.SplitAfter(body, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var files []CodeFile
	for i := 0; i < len(lines); {
		number := first + i
		if strip(lines[i]) == "" {
			i++
			continue
		}
		heading := codeHeading.FindStringSubmatch(strings.TrimRight(lines[i], "\r\n"))
		if heading == nil {
			return nil, fail("%s:%d: a code template's body holds only `## <path>` headings, each followed by one fenced block, the file's text", where, number)
		}
		path := strings.Trim(heading[1], "`")
		i++
		for i < len(lines) && strip(lines[i]) == "" {
			i++
		}
		var opening []string
		if i < len(lines) {
			opening = codeFence.FindStringSubmatch(lines[i])
		}
		if opening == nil {
			return nil, fail("%s:%d: the file %s has no fenced block under its heading", where, number, path)
		}
		fence := opening[1]
		i++
		start := i
		for i < len(lines) && !closes(strip(lines[i]), fence) {
			i++
		}
		if i == len(lines) {
			return nil, fail("%s:%d: the fenced block of %s is never closed", where, number, path)
		}
		files = append(files, CodeFile{path, strings.Join(lines[start:i], "")})
		i++
	}
	if len(files) == 0 {
		return nil, fail("%s: a code template's body holds the files it scaffolds, each a `## <path>` heading followed by one fenced block", where)
	}
	seen, twice := map[string]bool{}, map[string]bool{}
	for _, f := range files {
		twice[f.Path] = seen[f.Path]
		seen[f.Path] = true
	}
	var named []string
	for path, again := range twice {
		if again {
			named = append(named, path)
		}
	}
	if len(named) > 0 {
		return nil, fail("%s: a code template names each file once; it names %s twice", where, strings.Join(sortedStrings(named), ", "))
	}
	for _, f := range files {
		for _, m := range codePlaceholder.FindAllStringSubmatch(f.Path+f.Text, -1) {
			if !in(m[1], CodePlaceholders) {
				return nil, fail("%s: {{%s}} in %s is no placeholder; the placeholders are %s", where, m[1], f.Path, strings.Join(CodePlaceholders, ", "))
			}
		}
	}
	return files, nil
}

// closes reports whether a stripped line closes a fence: the fence's character only, at least as
// many as it opened with.
func closes(line, fence string) bool {
	return len(line) >= len(fence) && strings.Trim(line, fence[:1]) == ""
}

func sortedStrings(list []string) []string {
	m := map[string]bool{}
	for _, s := range list {
		m[s] = true
	}
	return sortedKeys(m)
}

// Scaffold is the files the code template scaffolds at path, each its text with the placeholders
// filled: a template of one file writes the file path, named by its stem; one of several writes
// them into the folder path, named by it; name names either otherwise; folder is the name of the
// folder that holds path. It writes nothing.
func Scaffold(t *Template, path, says, name, folder string) (map[string]string, error) {
	if t.Kind != codeKind {
		return nil, fail("%s: %s is a %s template; only a code template scaffolds, a document is filled (se template fill)", ScaffoldCall, t.Name, t.Kind)
	}
	single := len(t.Code) == 1
	if name == "" {
		base := filepath.Base(path)
		if single {
			base = strings.TrimSuffix(base, filepath.Ext(base))
		}
		name = base
	}
	if !codeName.MatchString(name) {
		return nil, fail("%s: %s is no name for a scaffolded file: lower-case letters, digits, dashes and underscores, a letter first", ScaffoldCall, repr(name))
	}
	says = joinWords(says)
	if says == "" || strings.Contains(says, `"""`) || strings.Contains(says, "`") {
		return nil, fail(`%s: says is the one line the file opens with, what it does; give it, without """ or backticks`, ScaffoldCall)
	}
	lower := strings.ToLower(name)
	values := map[string]string{"name": name, "ident": strings.Trim(notIdent.ReplaceAllString(lower, "_"), "_"),
		"package": notPackage.ReplaceAllString(lower, ""), "folder": folder, "says": says,
		"template": t.Repository + "/" + t.Name, "version": t.Version}
	filled := func(text string) string {
		return codePlaceholder.ReplaceAllStringFunc(text, func(m string) string { return values[m[2:len(m)-2]] })
	}
	if single {
		return map[string]string{path: filled(t.Code[0].Text)}, nil
	}
	made := map[string]string{}
	for _, f := range t.Code {
		made[filepath.Join(path, filepath.FromSlash(filled(f.Path)))] = filled(f.Text)
	}
	return made, nil
}

// ScaffoldRequest is what the verb scaffold asks: the code template, the file or folder it writes
// (relative to the checkout, or absolute), the one line the file opens with and, optionally, the
// name its placeholders take.
type ScaffoldRequest struct {
	Template string `json:"template"`
	Path     string `json:"path"`
	Says     string `json:"says"`
	Name     string `json:"name,omitempty"`
	// DryRun answers the files' texts (Texts) and writes nothing; it leaves out the check of a
	// file that exists, which the caller that writes them makes.
	DryRun bool `json:"dry_run,omitempty"`
}

// Scaffolded is what the verb scaffold answers: each file it wrote, with the template and version
// its marker records.
type Scaffolded struct {
	Template string            `json:"template"`
	Version  string            `json:"version"`
	Files    []string          `json:"files"`
	Texts    map[string]string `json:"texts,omitempty"`
}

// scaffoldVerb writes the files a code template makes at the path, each checked first against the
// template that claims it, or refuses, writing nothing: a file that exists, or one the template
// claiming it would refuse.
//
// It reads the checkout's templates from its working tree whatever --tree says, the tree the push
// gate reads, so a branch that changes a template scaffolds with the change.
func scaffoldVerb(_ context.Context, req ScaffoldRequest) (Scaffolded, error) {
	s.mu.Lock()
	tree := s.tree
	s.tree = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.tree = tree
		s.mu.Unlock()
	}()
	templates, err := catalog()
	if err != nil {
		return Scaffolded{}, err
	}
	t, err := named(templates, req.Template)
	if err != nil {
		return Scaffolded{}, err
	}
	s.mu.Lock()
	root := s.root
	s.mu.Unlock()
	at := func(file string) string { // a relative path is the checkout's
		if filepath.IsAbs(file) {
			return file
		}
		return filepath.Join(root, file)
	}
	folder := filepath.Base(filepath.Dir(filepath.Clean(at(filepath.FromSlash(req.Path)))))
	made, err := Scaffold(t, filepath.FromSlash(req.Path), req.Says, req.Name, folder)
	if err != nil {
		return Scaffolded{}, err
	}
	paths := sortedKeys(made)
	for _, file := range paths {
		if _, err := os.Stat(at(file)); err == nil && !req.DryRun {
			return Scaffolded{}, fail("%s: %s exists; a scaffold writes new files only, so edit the one there", ScaffoldCall, at(file))
		}
		relative, err := filepath.Rel(root, at(file))
		if err != nil || strings.HasPrefix(relative, "..") {
			continue
		}
		relative = filepath.ToSlash(relative)
		chosen, err := Select(templates, FileAction, made[file], nil, Where{Path: &relative})
		if err != nil {
			return Scaffolded{}, err
		}
		found := chosen.Findings
		if chosen.Template != nil {
			checked, err := CheckText(chosen.Template, Parse(chosen.Template, made[file], nil), nil)
			if err != nil {
				return Scaffolded{}, err
			}
			found = append(found, checked...)
		}
		var refused []string
		for _, f := range found {
			if f.Severity == Refuse {
				refused = append(refused, f.String())
			}
		}
		if len(refused) > 0 {
			return Scaffolded{}, fail("%s: %s scaffolds %s, which breaks the template that claims it; fix the template:\n%s", ScaffoldCall, t.Name, relative, strings.Join(refused, "\n"))
		}
	}
	answer := Scaffolded{Template: t.Name, Version: t.Version, Files: []string{}}
	if req.DryRun {
		answer.Texts = map[string]string{}
		for _, file := range paths {
			answer.Files = append(answer.Files, filepath.ToSlash(file))
			answer.Texts[filepath.ToSlash(file)] = made[file]
		}
		return answer, nil
	}
	for _, file := range paths {
		if err := os.MkdirAll(filepath.Dir(at(file)), 0o755); err != nil {
			return Scaffolded{}, err
		}
		if err := os.WriteFile(at(file), []byte(made[file]), 0o644); err != nil {
			return Scaffolded{}, err
		}
		answer.Files = append(answer.Files, at(file))
	}
	return answer, nil
}

// ScaffoldOwn answers the files SE's own code template req.Template scaffolds at req.Path, by
// path relative to SE's checkout se, filled and checked as the verb's dry run fills and checks
// them, its templates read from se's working tree; it writes nothing. A caller in Go, such as
// `se component add`, writes them where it scaffolds.
func ScaffoldOwn(ctx context.Context, se string, req ScaffoldRequest) (map[string]string, error) {
	s.mu.Lock()
	root, repository, own, tree, at, templates := s.root, s.repository, s.se, s.tree, s.at, s.templates
	s.root, s.repository, s.se, s.tree, s.at, s.templates = se, SERepository, se, true, "", ""
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.root, s.repository, s.se, s.tree, s.at, s.templates = root, repository, own, tree, at, templates
		s.mu.Unlock()
	}()
	req.DryRun = true
	answer, err := scaffoldVerb(ctx, req)
	return answer.Texts, err
}
