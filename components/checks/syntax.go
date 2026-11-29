package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"se/components/start"
)

// Fact is one syntax fact of a Python file, as scripts/python_syntax.py reads it with Python's own
// parser, which Go holds none of: its kind, line, value and extra (that script's docstring owns
// each kind).
type Fact struct {
	Kind  string
	Line  int
	Value string
	Extra string
}

// UnmarshalJSON reads a fact from its JSON array, `[kind, line, value, extra]`.
func (f *Fact) UnmarshalJSON(data []byte) error {
	var parts []any
	if err := json.Unmarshal(data, &parts); err != nil {
		return err
	}
	if len(parts) != 4 {
		return fmt.Errorf("a fact is [kind, line, value, extra], not %s", data)
	}
	f.Kind, _ = parts[0].(string)
	line, _ := parts[1].(float64)
	f.Line = int(line)
	f.Value, _ = parts[2].(string)
	switch extra := parts[3].(type) {
	case string:
		f.Extra = extra
	case float64:
		f.Extra = fmt.Sprint(int(extra))
	}
	return nil
}

// Run runs argv in dir with stdin on its standard input: its stdout, stderr and exit code; err
// where it did not start.
type Run func(ctx context.Context, dir string, argv []string, stdin string) (stdout, stderr string, code int, err error)

// Program is Run on the machine: the program as a child process, as the start runs SE's scripts
// (start.Loader: uv's environment as it expects it), stdin from a file of its own.
func Program(ctx context.Context, dir string, argv []string, stdin string) (string, string, int, error) {
	if stdin == "" {
		return start.Loader(ctx, dir, argv)
	}
	file, err := os.CreateTemp("", "se-checks-*.txt")
	if err != nil {
		return "", "", -1, err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(stdin)
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return "", "", -1, err
	}
	return start.LoaderFed(ctx, dir, argv, file.Name())
}

// Python is the argv of one of SE's scripts at se, run as SE runs its scripts: in SE's own
// environment, never the project's (scripts/se_script.py RUN).
func Python(se, script string, args ...string) []string {
	return append([]string{"uv", "run", "--no-project", "python", filepath.ToSlash(filepath.Join(se, "scripts", script))}, args...)
}

// Ground is the files the doors and the git-door check scan under root: the `.py` and `.go` files
// under Scanned, outside the skipped folders, relative to root with `/`, folder by folder in
// Scanned's order and by name within each.
func Ground(root string) []string {
	var found []string
	for _, folder := range Scanned {
		_ = filepath.WalkDir(filepath.Join(root, folder), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				if skipped[entry.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if ext := filepath.Ext(path); (ext == ".py" || ext == ".go") && entry.Type().IsRegular() {
				rel, _ := filepath.Rel(root, path)
				found = append(found, filepath.ToSlash(rel))
			}
			return nil
		})
	}
	return found
}

// AskFacts is the syntax facts of the Python files paths of root, asked of Python's own parser
// (scripts/python_syntax.py at se), and each one it could not read or parse, with why.
func AskFacts(ctx context.Context, run Run, se, root string, paths []string) (map[string][]Fact, map[string]string, error) {
	facts, unread := map[string][]Fact{}, map[string]string{}
	if len(paths) == 0 {
		return facts, unread, nil
	}
	argv := Python(se, "python_syntax.py", "--root", root)
	out, errs, code, err := run(ctx, se, argv, strings.Join(paths, "\n")+"\n")
	if err != nil {
		return nil, nil, fmt.Errorf("python_syntax.py does not start: %v", err)
	}
	if code != 0 {
		return nil, nil, fmt.Errorf("python_syntax.py exited with %d: %s", code, strings.TrimSpace(errs+out))
	}
	var answer struct {
		Files map[string]struct {
			Features []Fact `json:"features"`
			Error    string `json:"error"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(out), &answer); err != nil {
		return nil, nil, fmt.Errorf("python_syntax.py answered no JSON: %v", err)
	}
	for path, file := range answer.Files {
		if file.Error != "" {
			unread[path] = file.Error
		} else {
			facts[path] = file.Features
		}
	}
	return facts, unread, nil
}

// ReadSource reads the ground of root: each file's text, the Python files' facts, and each file
// that is not UTF-8 or does not parse.
func ReadSource(ctx context.Context, run Run, se, root string) (Source, error) {
	source := Source{Paths: Ground(root), Texts: map[string]string{}, Unread: map[string]string{}}
	var python []string
	for _, path := range source.Paths {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			source.Unread[path] = "OSError: " + err.Error()
			continue
		}
		if !utf8.Valid(data) {
			source.Unread[path] = "UnicodeDecodeError: not UTF-8"
			continue
		}
		source.Texts[path] = string(data)
		if strings.HasSuffix(path, ".py") {
			python = append(python, path)
		}
	}
	facts, unread, err := AskFacts(ctx, run, se, root, python)
	if err != nil {
		return Source{}, err
	}
	source.Facts = facts
	for path, why := range unread {
		source.Unread[path] = why
	}
	return source, nil
}
