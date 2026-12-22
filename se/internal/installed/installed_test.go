package installed_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"se/internal/installed"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
)

// The lock file is all that the reader needs of an installation, whoever wrote it.
func TestReadsALockFileOfAnyWriter(t *testing.T) {
	fs := files.NewFake(files.Rules{Install: "/h/.se", Home: "/h", Repo: "/w"})
	r := releases.NewFake(nil, nil)
	x := sio.IO{Files: fs, Home: "/h", Install: "/h/.se", Releases: r}
	if l, err := installed.Read(x); err != nil || l.SE != "" || len(installed.Verify(x)) > 0 || len(installed.Upgrades(x)) > 0 {
		t.Errorf("no installation: %+v %v", l, err)
	}
	put := func(p, s string) {
		t.Helper()
		if err := fs.Write("/h/.se/"+p, []byte(s), files.Installer); err != nil {
			t.Fatal(err)
		}
	}
	put("bin/se", "program")
	put("apm.lock", `{"format": "apm-lock/1", "se": "7.0.0", "components": {}, "files": {"bin/se": "`+installed.Sum([]byte("program"))+`"}}`)
	if v := installed.Verify(x); len(v) > 0 {
		t.Errorf("verify: %q; want nothing", v)
	}
	if u := installed.Upgrades(x); len(u) != 1 || !strings.HasPrefix(u[0], "se 7.0.0 -> ") {
		t.Errorf("upgrades: %q; want one of se", u)
	}
	put("bin/se", "changed")
	if v := installed.Verify(x); len(v) != 1 || !strings.Contains(v[0], "(bin/se)") {
		t.Errorf("verify after a change: %q; want bin/se named", v)
	}
	put("apm.lock", "{")
	if v := installed.Verify(x); len(v) != 1 || !strings.Contains(v[0], "cannot read the lockfile") {
		t.Errorf("verify of a broken lock file: %q", v)
	}
}

// Only the program behind RUNME imports the installer: another one can replace it, and no other part of SE changes.
func TestOnlyRunmeImportsTheInstaller(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return nil // a broken file of a test's data
		}
		rel, _ := filepath.Rel(root, p)
		for _, i := range f.Imports {
			if n, _ := strconv.Unquote(i.Path.Value); n == "se/internal/install" && filepath.ToSlash(filepath.Dir(rel)) != "internal/runme" {
				t.Errorf("%s imports the installer; read the installation with se/internal/installed", filepath.ToSlash(rel))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
