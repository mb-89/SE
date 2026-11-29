package template

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"kern/v4/git"
)

// caseGit is the git a repository case gives (tests/template_cases.py CaseGit): each clone's HEAD and
// what origin's refs hold; any other command fails, as git without a repository does.
type caseGit struct {
	root string
	c    Object
}

func (g caseGit) Run(_ context.Context, cmd git.Command) (string, error) {
	dir, args := cmd.Dir, cmd.Args
	if len(args) > 1 && args[0] == "-C" {
		dir, args = args[1], args[2:]
	}
	relative := ""
	if rel, err := filepath.Rel(g.root, dir); err == nil && !strings.HasPrefix(rel, "..") {
		relative = filepath.ToSlash(rel)
	}
	refuse := func(stderr string) (string, error) {
		return "", &git.Error{Command: cmd, Code: 128, Stderr: stderr, Err: os.ErrInvalid}
	}
	if len(args) == 2 && args[0] == "rev-parse" && args[1] == "HEAD" && relative != "" {
		heads, _ := g.c.Value("heads").(Object)
		if head, ok := heads.Value(strings.TrimPrefix(relative, "app/")).(string); ok {
			return head + "\n", nil
		}
		return refuse("fatal: not a git repository\n")
	}
	origin := Object{}
	if relative == "app" {
		origin, _ = g.c.Value("origin").(Object)
	}
	if len(args) == 6 && args[0] == "ls-tree" && args[1] == "-r" && args[2] == "--name-only" {
		if files, ok := origin.Value(args[3]).(Object); ok {
			var paths []string
			for _, pair := range files {
				if strings.HasPrefix(pair.Key, args[5]+"/") {
					paths = append(paths, pair.Key)
				}
			}
			sort.Strings(paths)
			listed := ""
			for _, path := range paths {
				listed += path + "\n"
			}
			return listed, nil
		}
	}
	if len(args) == 2 && args[0] == "show" {
		if ref, path, ok := strings.Cut(args[1], ":"); ok {
			if files, ok := origin.Value(ref).(Object); ok {
				if text, ok := files.Value(path).(string); ok {
					return text, nil
				}
			}
		}
	}
	return refuse("fatal: Not a valid object name " + args[len(args)-1] + "\n")
}

// The Go component resolves a project's templates as templates.py `catalog` does: its own at
// origin's integration branch or in its working tree, then each pinned template repository, then
// SE's, and refuses each pin that does not resolve with the Python engine's words.
func TestTemplateRepositoriesResolveAsThePythonEnginesCatalog(t *testing.T) {
	set, ok := readCases(t)["repositories.json"]
	if !ok {
		t.Fatal("no repositories.json among the shared cases")
	}
	se, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	c := &checker{t: t}
	cases := set.Value("cases").([]any)
	for _, item := range cases {
		cs := item.(Object)
		name := cs.Value("name").(string)
		tmp, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range cs.Value("files").(Object) {
			path := filepath.Join(tmp, filepath.FromSlash(pair.Key))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(pair.Value.(string)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		local := filepath.Join(tmp, "machine", ".se", "local.toml")
		if text, ok := cs.Value("local").(string); ok {
			if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(local, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		saved := localConfig
		localConfig = func() string { return local }
		restore := git.Use(caseGit{tmp, cs})
		catalog, err := CatalogAt(filepath.Join(tmp, "app"), ProjectRepository, se)
		restore()
		localConfig = saved
		if want, ok := cs.Get("error"); ok {
			got := "<resolves>"
			if err != nil {
				got = strings.ReplaceAll(err.Error(), tmp, "<tmp>")
			}
			c.same(name, "error", got, want.(string))
			continue
		}
		if err != nil {
			c.same(name, "error", err.Error(), "")
			continue
		}
		got := []any{}
		for _, key := range sortedKeys(catalog) {
			tmpl := catalog[key]
			got = append(got, []any{tmpl.Name, tmpl.Repository, tmpl.Path, tmpl.Digest})
		}
		c.same(name, "templates", asJSON(got), asJSON(cs.Value("templates")))
	}
	if c.failed > 0 {
		t.Errorf("%d of %d resolutions differ from the Python engine's", c.failed, len(cases))
	}
}

// A go pin above major 1 of a module path without /v<major>, as kern's is, is required with
// +incompatible: its version is the one before the mark, as se_modules.py `go_require` reads it.
func TestAGoPinsIncompatibleRequireIsItsVersion(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module se\n\nrequire (\n\tkern v3.0.0+incompatible // the core\n)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "se.toml"), []byte("[components.kern]\ngo = true\n\n[components.obs]\nversion = \"^1\"\noptional = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	found, err := Components(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 || found[0] != (Declared{Name: "kern", Version: "3.0.0", Go: "go.mod"}) ||
		found[1] != (Declared{Name: "obs", Version: "^1", Optional: true}) {
		t.Fatalf("%+v", found)
	}
}

// A go pin whose module carries its major in its path, kern/v4, is the module kern, as
// se_modules.py `go_module` reads it; a longer path under kern is another module.
func TestAGoPinWithItsMajorInThePathIsTheModule(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module se\n\nrequire (\n\tkern/tools v1.0.0\n\tkern/v4 v4.3.0\n)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "se.toml"), []byte("[components.kern]\ngo = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	found, err := Components(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0] != (Declared{Name: "kern", Version: "4.3.0", Go: "go.mod"}) {
		t.Fatalf("%+v", found)
	}
}
