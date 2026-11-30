package checks

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"kern/v4/cli"
	"kern/v4/git"
	"se/components/wrapup"
)

// WindowsParityVerb is `se windows-parity`, the check of windows.go: the whole tree by default,
// what a commit changes with --staged (the commit hook), what pushed commits change with --rev and
// --range (the push hook).
var WindowsParityVerb = cli.Verb{
	Name: "windows-parity",
	Args: "[--repo DIR] [--staged | --rev REV --range RANGE]",
	Doc:  "the mistakes that pass on Linux and fail on Windows: line endings, PowerShell strings, test paths; exit code 0 passed (or only warned), 1 a finding in a file checked, 2 the tree cannot be read",
	Flags: func(fs *flag.FlagSet) {
		fs.String("repo", "", "the checkout (default: here)")
		fs.Bool("staged", false, "check the files the staged commit changes, as the commit hook does")
		fs.String("rev", "", "check the files the pushed commits change at this commit, as the push hook does")
		fs.String("range", "", "with --rev: the pushed commits, as git log takes them (`<old>..<new> --not --remotes=<remote>`)")
	},
	Run: func(c *cli.Call) int {
		p := ParityRun{Root: root(c.String("repo")), Staged: c.Bool("staged"), Rev: c.String("rev"), Range: c.String("range")}
		if (p.Rev == "") != (p.Range == "") || p.Rev != "" && p.Staged {
			fmt.Fprintln(c.Stderr, "windows-parity: --rev and --range go together, and never with --staged")
			return 2
		}
		p.Note = NoteOnce(wrapup.Env{Root: p.Root}.Defaults())
		return p.Check(context.Background(), c.Stdout)
	},
}

// NoteOnce keeps a text as the session's local note (`se note`) where no note holds it yet.
func NoteOnce(env wrapup.Env) func(text string) error {
	return func(text string) error {
		kept, err := env.Notes()
		if err != nil {
			return err
		}
		for _, note := range kept {
			if note == text {
				return nil
			}
		}
		return env.Note(text)
	}
}

// ParityRun is one run of the check: the checkout, which of its trees it reads, and where each
// finding is kept as a local note (none where Note is nil).
type ParityRun struct {
	Root   string
	Staged bool
	Rev    string
	Range  string
	Note   func(text string) error
}

// tree is what one run reads: each file checked by name, the attributes' text (present false where
// the tree has none), and whether a change touches them.
type parityTree struct {
	files      map[string]string
	attributes string
	present    bool
	changed    bool
}

// Check reads the tree, prints each finding and keeps it as a note: exit code 0 passed or only
// warned, 1 a finding in a file checked, 2 the tree cannot be read.
func (p ParityRun) Check(ctx context.Context, out io.Writer) int {
	t, err := p.read(ctx)
	if err != nil {
		fmt.Fprintf(out, "windows-parity: could not read %s: %v\n", p.Root, err)
		return 2
	}
	found := ParityTree(t.files, t.attributes, t.present)
	refused, warned := 0, 0
	for _, finding := range found {
		line := finding.String()
		if finding.Path == Attributes && !t.changed {
			line = "warning: " + line
			warned++
		} else {
			refused++
		}
		fmt.Fprintln(out, "windows-parity: "+line)
		if p.Note != nil {
			if err := p.Note("windows-parity: " + finding.String()); err != nil {
				fmt.Fprintf(out, "windows-parity: could not keep the note: %v\n", err)
				return 2
			}
		}
	}
	if refused > 0 {
		fmt.Fprintf(out, "windows-parity: refused (%d finding(s)) in %s: fix each, or give its line a reason in a comment, `%s <why>`, on it or the line above (se help windows-parity); each is kept as a local note (se note --list)\n",
			refused, p.Root, ExceptionMark)
		return 1
	}
	warnings := ""
	if warned > 0 {
		warnings = fmt.Sprintf(", %d warning(s)", warned)
	}
	fmt.Fprintf(out, "windows-parity: passed (%d file(s)%s) in %s\n", len(t.files), warnings, p.Root)
	return 0
}

// ParityTree is the findings of a tree: each file's, then the attributes' (missing where present is
// false), in path order.
func ParityTree(files map[string]string, attributes string, present bool) []Parity {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var found []Parity
	if !present {
		found = MissingAttributes()
	} else {
		found = ParityFindings(Attributes, attributes)
	}
	for _, name := range names {
		if name != Attributes {
			found = append(found, ParityFindings(name, files[name])...)
		}
	}
	return found
}

func (p ParityRun) read(ctx context.Context) (parityTree, error) {
	run := func(args ...string) (string, error) { return git.Run(ctx, p.Root, args...) }
	split := func(out string) []string {
		var names []string
		for _, name := range strings.FieldsFunc(out, func(r rune) bool { return r == 0 || r == '\n' }) {
			if name != "" {
				names = append(names, name)
			}
		}
		return names
	}
	t := parityTree{files: map[string]string{}, changed: true}
	switch {
	case p.Staged:
		all, err := run("ls-files", "-z")
		if err != nil {
			return t, err
		}
		changed := split(all)
		if _, err := run("rev-parse", "--verify", "-q", "HEAD"); err == nil {
			diff, err := run("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=d", "HEAD")
			if err != nil {
				return t, err
			}
			changed = split(diff)
		}
		show := func(name string) (string, error) { return run("show", ":"+name) }
		return t, t.fill(split(all), changed, show)
	case p.Rev != "":
		all, err := run("ls-tree", "-r", "--name-only", "-z", p.Rev)
		if err != nil {
			return t, err
		}
		log, err := run(append([]string{"log", "--format=", "--name-only", "-z", "--no-renames", "--diff-filter=d"}, strings.Fields(p.Range)...)...)
		if err != nil {
			return t, err
		}
		show := func(name string) (string, error) { return run("show", p.Rev+":"+name) }
		return t, t.fill(split(all), split(log), show)
	}
	all, err := run("ls-files", "-z")
	if err != nil {
		return t, err
	}
	h := &Hygiene{Root: p.Root}
	var present []string
	for _, name := range split(all) {
		if _, err := os.Stat(h.file(name)); err == nil {
			present = append(present, name)
		}
	}
	err = t.fill(present, present, func(name string) (string, error) {
		text, ok := h.text(name)
		if !ok {
			return "", errBinary
		}
		return text, nil
	})
	t.changed = true // the whole tree is checked, its attributes too
	return t, err
}

var errBinary = errors.New("a binary file")

// fill reads the files of all the check reads that changed names, and the attributes.
func (t *parityTree) fill(all, changed []string, read func(string) (string, error)) error {
	inTree := map[string]bool{}
	for _, name := range all {
		inTree[name] = true
	}
	t.changed = false
	for _, name := range changed {
		if !inTree[name] {
			continue
		}
		if name == Attributes {
			t.changed = true
			continue
		}
		if !ParityFile(name) {
			continue
		}
		text, err := read(name)
		if errors.Is(err, errBinary) {
			continue
		}
		if err != nil {
			return err
		}
		t.files[name] = text
	}
	if t.present = inTree[Attributes]; t.present {
		text, err := read(Attributes)
		if err != nil {
			return err
		}
		t.attributes = text
	}
	return nil
}

// windowsParity is the hygiene check windows-parity over the whole tree.
func (h *Hygiene) windowsParity() ([]string, error) {
	files, err := h.Tracked()
	if err != nil {
		return nil, err
	}
	texts, attributes, present := map[string]string{}, "", false
	for _, name := range files {
		if !ParityFile(name) {
			continue
		}
		text, ok := h.text(name)
		if !ok {
			continue
		}
		if name == Attributes {
			attributes, present = text, true
			continue
		}
		texts[name] = text
	}
	var found []string
	for _, finding := range ParityTree(texts, attributes, present) {
		found = append(found, finding.String())
	}
	return found, nil
}
