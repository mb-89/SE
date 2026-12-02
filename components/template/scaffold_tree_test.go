package template

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kern/v4/git"
)

// originGit is a checkout whose origin's integration branch holds the files of main: `ls-tree` of
// origin/main lists them, `show` of their ids gives them; every other command fails, as git
// without what it asks does.
type originGit map[string]string

func (g originGit) Run(_ context.Context, cmd git.Command) (string, error) {
	args := cmd.Args
	if len(args) > 1 && args[0] == "-C" {
		args = args[2:]
	}
	if len(args) == 7 && args[0] == "ls-tree" && args[4] == "origin/main" { // -r -l -z: each blob's id is origin/main:<path>
		listed := ""
		for _, path := range sortedKeys(g) {
			listed += fmt.Sprintf("100644 blob origin/main:%s %d\t%s\x00", path, len(g[path]), path)
		}
		return listed, nil
	}
	if len(args) > 2 && args[0] == "show" && args[1] == "--no-textconv" {
		shown := ""
		for _, id := range args[2:] {
			text, ok := g[strings.TrimPrefix(id, "origin/main:")]
			if !ok {
				return "", &git.Error{Command: cmd, Code: 128, Stderr: "fatal: not here\n", Err: os.ErrInvalid}
			}
			shown += text
		}
		return shown, nil
	}
	return "", &git.Error{Command: cmd, Code: 128, Stderr: "fatal: not here\n", Err: os.ErrInvalid}
}

const treeNote = "---\nname: thing\nversion: 1.0.0\nkind: code\nreader: fleet\nsays: \"A thing.\"\ntags: [\"code\"]\n" +
	"applies:\n  actions: [\"file.write\"]\n  paths: [\"things/*.txt\"]\n  marker_pattern: \"# thing .*\"\n" +
	"adapter:\n  lines:\n    - pattern: \"# thing .*\"\n      first: true\n      says: \"the marker\"\n---\n\n"

// countingGit is originGit, counting the `show`s of blobs it answers.
type countingGit struct {
	files originGit
	shows int
}

func (g *countingGit) Run(ctx context.Context, cmd git.Command) (string, error) {
	if slices.Contains(cmd.Args, "--no-textconv") {
		g.shows++
	}
	return g.files.Run(ctx, cmd)
}

// A process reads a ref's templates once until a blob changes: a later call lists them and shows
// nothing, and what one caller changes in its files the next does not read.
func TestARefsTemplatesAreShownOnceUntilTheyChange(t *testing.T) {
	root := t.TempDir()
	note := treeNote + "## {{name}}.txt\n\n```text\n# thing {{version}}\n```\n"
	g := &countingGit{files: originGit{"templates/thing.md": note}}
	defer git.Use(g)()
	first := gitFilesAt(root, "origin/main")
	first["thing.md"] = "changed by its caller"
	if second := gitFilesAt(root, "origin/main"); g.shows != 1 || second["thing.md"] != note {
		t.Fatalf("a second read showed %d times and read %q", g.shows, second["thing.md"])
	}
	g.files["templates/thing.md"] = note + "More.\n"
	if third := gitFilesAt(root, "origin/main"); g.shows != 2 || third["thing.md"] != note+"More.\n" {
		t.Fatalf("a read after the blob changed showed %d times and read %q", g.shows, third["thing.md"])
	}
}

// The scaffold reads the checkout's templates from its working tree, the tree the push gate reads,
// not origin's integration branch, so a branch that changes a template scaffolds with the change;
// a README beside the templates is no template and loads nothing (templateFile).
func TestTheScaffoldReadsTheWorkingTreesTemplatesAndAReadmeIsNoTemplate(t *testing.T) {
	root := t.TempDir()
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	main := treeNote + "## {{name}}.txt\n\n```text\n# thing {{version}}\nOn main.\n```\n"
	write("templates/thing.md", treeNote+"## {{name}}.txt\n\n```text\n# thing {{version}}\nOn the branch.\n```\n")
	write("templates/README.md", "# Templates\n\nWhat this folder holds, and no front matter.\n")
	restore := git.Use(originGit{"templates/thing.md": main, "templates/README.md": "# Templates\n"})
	defer restore()
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	serving(t, root, "project", se, false)
	request := `{"template": "thing", "path": "things/x.txt", "says": "X.", "dry_run": true}`
	answer, err := Ask(context.Background(), "scaffold", strings.NewReader(request))
	if err != nil {
		t.Fatalf("scaffold answers %v, and wants the working tree's template, its README left out", err)
	}
	text := answer.(Scaffolded).Texts["things/x.txt"] // keyed by the request's path, `/`-separated
	if !strings.Contains(text, "On the branch.") {
		t.Fatalf("scaffold wrote %q, and wants the working tree's template, not origin/main's", text)
	}
	if !templateFile("thing.md") || templateFile(ReadmeFile) || !templateFile(TermsFile) {
		t.Fatalf("templateFile reads a note and the terms, and no README")
	}
}

// A repository `se new repo` fills for a library kind scaffolds code: its templates/ holds a
// README and no template the loader refuses, so `python-module` writes src/<package>/x.py there
// (SE#2180).
func TestALibraryRepositoryFromTheSoftwareTemplatesScaffoldsAModule(t *testing.T) {
	se, _ := filepath.Abs(filepath.Join("..", ".."))
	root := t.TempDir()
	for _, template := range []string{"software", "software-python-library"} {
		files, err := ScaffoldOwn(context.Background(), se, ScaffoldRequest{Template: template, Path: ".", Says: "Shared code.", Name: "se-pylib"})
		if err != nil {
			t.Fatalf("scaffold %s answers %v", template, err)
		}
		for path, text := range files {
			target := filepath.Join(root, path)
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(target, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "templates", ReadmeFile)); err != nil {
		t.Fatalf("the library's templates/ holds no README: %v", err)
	}
	restore := git.Use(originGit{})
	defer restore()
	serving(t, root, "project", se, false)
	request := `{"template": "python-module", "path": "src/se_pylib/x.py", "says": "Does one thing."}`
	answer, err := Ask(context.Background(), "scaffold", strings.NewReader(request))
	if err != nil {
		t.Fatalf("scaffold in the library answers %v, and wants src/se_pylib/x.py", err)
	}
	if made := answer.(Scaffolded); len(made.Files) != 1 || !strings.HasSuffix(filepath.ToSlash(made.Files[0]), "src/se_pylib/x.py") {
		t.Fatalf("scaffold in the library wrote %v, and wants src/se_pylib/x.py", made.Files)
	}
}

// A templates/ folder's README says what the folder is for; no engine reads it as a template, so a
// folder holding one loads, from a checkout and as --templates alike (SE#2180).
func TestAReadmeBesideTheTemplatesIsNoTemplate(t *testing.T) {
	root := t.TempDir()
	note := "---\nname: one\nversion: 1.0.0\nkind: document\ntags: [\"test\"]\nreader: owner\nsays: A template.\n" +
		"applies:\n  actions: [\"issue.create\"]\nfields:\n  - name: goal\n    kind: text\n    required: true\n---\n\n## Goal\n\n<!-- goal: The goal. -->\n"
	writeFile(t, filepath.Join(root, "templates", "one.md"), note)
	writeFile(t, filepath.Join(root, "templates", ReadmeFile), "# Templates\n\nNo front matter.\n")
	catalog, err := LoadFolder(filepath.Join(root, "templates"), ProjectRepository)
	if err != nil || len(catalog) != 1 || catalog["one"] == nil {
		t.Fatalf("the folder loads %v, %v; want the template one alone", catalog, err)
	}
}
