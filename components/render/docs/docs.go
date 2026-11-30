// Package docs builds SE's documentation, one HTML file, from `docs.md` with obs (`se render docs`).
// docs/documentation.md "Documentation" owns what it builds and where it is published.
//
// The build reads a copy of the manifest's folder (ReadingCopy): no dot entries, no `__pycache__`,
// no note asking for a verdict (WithoutVerdict), the rule book shown as one table of its rules with a
// note per rule (RuleTable), and, where the folder holds a RUNME.sh, that script run once in the copy
// first, so the command fence's run of it there only hands `--help` on. obs then builds the copy
// through its adapter with obs's default lints; every warning, long paragraphs, broken links and
// missing notes included, fails the build. Exit code 0: built without a warning; 1: the build failed
// or obs warned (each warning is printed); 2: a setup error.
package docs

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"se/components/render/obs"
)

// Manifest is the manifest note the build reads by default, in SE's checkout.
const Manifest = "docs.md"

// Book is the rule book's place in the manifest's folder; the build shows it as one table of its rules.
var Book = filepath.Join("src", "skills", "work-model", "references", "rules.md")

// coreConfig is obs's core configuration for the build: its lints at obs's defaults.
func coreConfig(manifest string) string {
	return `{"input": {"manifestFilename": "` + manifest + `", "projectConfigFilename": "cfg.json"}, "execution": {"commandTimeoutSeconds": 15}}`
}

// Options are one build's: the manifest, the HTML file, and the obs Document to write beside ("" none).
type Options struct{ Source, Destination, Document string }

// Builder is what a build runs on: the obs door and where it prints.
type Builder struct {
	Door           *obs.Door
	Stdout, Stderr io.Writer
}

func inside(path, folder string) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Build builds the manifest o.Source into o.Destination from a copy of its folder and, with
// o.Document, writes there the obs Document the page was built from.
func (b *Builder) Build(ctx context.Context, o Options) int {
	source, _ := filepath.Abs(o.Source)
	destination, _ := filepath.Abs(o.Destination)
	folder := filepath.Dir(source)
	if inside(destination, folder) {
		fmt.Fprintf(b.Stderr, "render docs: --destination %s is inside the manifest's folder %s: the page would become a file of the notes "+
			"it is built from. Name a --destination outside %s.\n", destination, folder, folder)
		return 2
	}
	dir, err := b.Door.Dir(ctx)
	if err != nil {
		fmt.Fprintf(b.Stderr, "render docs: %v\n", err)
		return 2
	}
	scratch, err := os.MkdirTemp("", "docs-")
	if err != nil {
		fmt.Fprintf(b.Stderr, "render docs: %v\n", err)
		return 2
	}
	defer os.RemoveAll(scratch)
	vault := filepath.Join(scratch, filepath.Base(folder))
	if err := ReadingCopy(folder, vault); err != nil {
		fmt.Fprintf(b.Stderr, "render docs: %v\n", err)
		return 2
	}
	if err := RuleTable(vault); err != nil {
		fmt.Fprintf(b.Stderr, "render docs: %v\n", err)
		return 1
	}
	if b.runme(ctx, vault, folder) != 0 {
		return 2
	}
	config := filepath.Join(scratch, "obs-config.json")
	if err := os.WriteFile(config, []byte(coreConfig(filepath.Base(source))), 0o644); err != nil {
		fmt.Fprintf(b.Stderr, "render docs: %v\n", err)
		return 2
	}
	args := []string{"--config", config, "--source", filepath.Join(vault, filepath.Base(source))}
	if o.Document != "" {
		document, _ := filepath.Abs(o.Document)
		args = append(args, "--document", document)
	}
	args = append(args, "--destination", destination, "--execute-commands")
	code := b.Door.Document(ctx, dir, args, obs.Options{Tool: "render docs", Renamed: [2]string{vault, folder}})
	if code == 0 {
		fmt.Fprintf(b.Stdout, "render docs: built %s\n", destination)
	}
	return code
}

// runme runs `sh RUNME.sh --help` once in the copy's root, where it holds a RUNME.sh, so what RUNME
// installs lands in the home and in the copy before obs, and the command fence's run of it there
// only hands `--help` on, within obs's command timeout. Its stdout is discarded, its stderr passed on
// with the copy's folder named as folder. 1 where it fails, else 0.
func (b *Builder) runme(ctx context.Context, vault, folder string) int {
	if info, err := os.Stat(filepath.Join(vault, "RUNME.sh")); err != nil || info.IsDir() {
		return 0
	}
	said := b.Door.Run(ctx, obs.Call{Dir: vault, Argv: []string{"sh", "RUNME.sh", "--help"}, Env: b.Door.ChildEnvironment()})
	if said.Stderr != "" {
		fmt.Fprint(b.Stderr, strings.ReplaceAll(said.Stderr, vault, folder))
	}
	if said.Err != nil || said.Code != 0 {
		code := said.Code
		if said.Err != nil {
			code = 127
		}
		fmt.Fprintf(b.Stderr, "render docs: sh RUNME.sh --help in the build's copy of %s failed with exit code %d; the pinned se must be in ~/.se/bin: "+
			"run bash scripts/bootstrap.sh --binary in the checkout first (docs/documentation.md \"Documentation\")\n", folder, code)
		return 1
	}
	return 0
}

// ReadingCopy copies folder to copy as obs reads it (no dot entries, no `__pycache__`; a symbolic
// link stays one), with no note asking for a verdict (WithoutVerdict). Each later step of the build
// that adjusts the notes it reads adjusts this copy.
func ReadingCopy(folder, copy string) error {
	err := filepath.Walk(folder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(folder, path)
		name := info.Name()
		if rel != "." && (strings.HasPrefix(name, ".") || name == "__pycache__") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(copy, rel)
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case info.IsDir():
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, ".md") {
			data = []byte(WithoutVerdict(string(data)))
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
	return err
}

// eachNote calls change on the text of each Markdown note under root that is no symbolic link,
// writing back what it changed.
func eachNote(root string, change func(string) string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !strings.HasSuffix(path, ".md") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if changed := change(string(data)); changed != string(data) {
			return os.WriteFile(path, []byte(changed), info.Mode().Perm())
		}
		return nil
	})
}

// link is a Markdown link's target into the rule book: its path and its anchor.
var link = regexp.MustCompile(`(\]\()([^)\s#]*rules\.md)#([^)\s]+)(\))`)

// RuleTable shows the copy's rule book as one table of its rules: its page and a note per rule
// beside it (RuleBook), and every link to a rule's heading pointed at that rule's note by its path
// from the copy's root, the one form obs-html opens a note by. A vault without the book is left as
// it is; a rule note that would overwrite a file is an error naming it.
func RuleTable(vault string) error {
	book := filepath.Join(vault, Book)
	data, err := os.ReadFile(book)
	if err != nil {
		return nil
	}
	shown := RuleBook(string(data))
	for _, name := range shown.Order {
		if _, err := os.Lstat(filepath.Join(filepath.Dir(book), name)); err == nil {
			return fmt.Errorf("the rule note %s would overwrite the file of that name beside the rule book; rename that file",
				filepath.ToSlash(filepath.Join(filepath.Dir(Book), name)))
		}
	}
	if err := os.WriteFile(book, []byte(shown.Page), 0o644); err != nil {
		return err
	}
	for _, name := range shown.Order {
		if err := os.WriteFile(filepath.Join(filepath.Dir(book), name), []byte(shown.Notes[name]), 0o644); err != nil {
			return err
		}
	}
	return eachNote(vault, func(text string) string {
		return link.ReplaceAllStringFunc(text, func(found string) string {
			m := link.FindStringSubmatch(found)
			id, ok := shown.Anchors[m[3]]
			if !ok {
				return found
			}
			return m[1] + filepath.ToSlash(filepath.Join(filepath.Dir(Book), id+".md")) + m[4]
		})
	})
}

var (
	obsKey   = regexp.MustCompile(`^obs\s*:`)
	blessKey = regexp.MustCompile(`^['"]?bless['"]?\s*:`)
	blessIn  = regexp.MustCompile(`^\s+['"]?bless['"]?\s*:`)
)

func indent(line string) int { return len(line) - len(strings.TrimLeft(line, " \t\n\r\f\v")) }

// WithoutVerdict is a note's text whose frontmatter asks for no verdict: the `bless` key leaves its
// `obs` mapping, an `obs` mapping left empty leaves the frontmatter, and a frontmatter left empty
// leaves the note. By text, as the deck edits a manifest's frontmatter; everything else stays.
func WithoutVerdict(text string) string {
	lines := strings.Split(text, "\n")
	bare := func(n int) string { return strings.TrimSpace(strings.TrimRight(lines[n], "\r")) }
	if bare(0) != "---" {
		return text
	}
	end := -1
	for n := 1; n < len(lines); n++ {
		if bare(n) == "---" {
			end = n
			break
		}
	}
	if end < 0 {
		return text
	}
	start := -1
	for n := 1; n < end; n++ {
		if obsKey.MatchString(lines[n]) {
			start = n
			break
		}
	}
	if start < 0 {
		return text
	}
	head, value, _ := strings.Cut(lines[start], ":")
	value = strings.TrimSpace(value)
	switch {
	case strings.HasPrefix(value, "{"):
		entries, ok := flowEntries(value)
		if !ok {
			return text
		}
		var kept []string
		for _, e := range entries {
			if !blessKey.MatchString(e) {
				kept = append(kept, e)
			}
		}
		if len(kept) == len(entries) {
			return text
		}
		var replaced []string
		if len(kept) > 0 {
			replaced = []string{head + ": {" + strings.Join(kept, ", ") + "}"}
		}
		lines = append(append(append([]string{}, lines[:start]...), replaced...), lines[start+1:]...)
		end += len(replaced) - 1
	case value == "":
		block := start + 1
		for block < end && (strings.TrimSpace(lines[block]) == "" || lines[block][0] == ' ' || lines[block][0] == '\t') {
			block++
		}
		bless := -1
		for n := start + 1; n < block; n++ {
			if blessIn.MatchString(lines[n]) {
				bless = n
				break
			}
		}
		if bless < 0 {
			return text
		}
		own := indent(lines[bless])
		stop := bless + 1
		for stop < block && (strings.TrimSpace(lines[stop]) == "" || indent(lines[stop]) > own) {
			stop++
		}
		lines = append(lines[:bless:bless], lines[stop:]...)
		block -= stop - bless
		end -= stop - bless
		empty := true
		for n := start + 1; n < block; n++ {
			if strings.TrimSpace(lines[n]) != "" {
				empty = false
			}
		}
		if empty {
			lines = append(lines[:start:start], lines[block:]...)
			end -= block - start
		}
	default:
		return text
	}
	for n := 1; n < end; n++ {
		if strings.TrimSpace(lines[n]) != "" {
			return strings.Join(lines, "\n")
		}
	}
	return strings.Join(lines[end+1:], "\n")
}

// flowEntries are the top-level entries of a YAML flow mapping `{a: 1, b: {c: 2}}`; false where it is
// not one this reader splits (unbalanced, or text after its closing brace).
func flowEntries(value string) ([]string, bool) {
	depth, quote := 0, rune(0)
	var entries []string
	var current strings.Builder
	runes := []rune(value)
	for i, c := range runes {
		if quote != 0 {
			current.WriteRune(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch {
		case c == '\'' || c == '"':
			quote = c
		case c == '{' || c == '[':
			depth++
			if depth == 1 {
				continue
			}
		case c == '}' || c == ']':
			depth--
			if depth == 0 {
				rest := strings.TrimSpace(string(runes[i+1:]))
				if rest != "" && !strings.HasPrefix(rest, "#") {
					return nil, false
				}
				entries = append(entries, strings.TrimSpace(current.String()))
				var found []string
				for _, e := range entries {
					if e != "" {
						found = append(found, e)
					}
				}
				return found, true
			}
		case c == ',' && depth == 1:
			entries = append(entries, strings.TrimSpace(current.String()))
			current.Reset()
			continue
		}
		current.WriteRune(c)
	}
	return nil, false
}
