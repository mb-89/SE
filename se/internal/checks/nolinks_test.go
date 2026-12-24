// traces: Q12
package checks

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
)

// test.link (Q12): each call of a test that makes a link gives one finding with its line. A copy, a call in a string or
// a comment, and a call outside a test give none.
func TestNoLinksInTests(t *testing.T) {
	for _, c := range []struct {
		name, p, text string
		want          []string // "<line> <call>"
	}{
		{"go", "a/x_test.go", "package a\n\nimport (\n\t\"os\"\n\t\"syscall\"\n)\n\nfunc f() {\n\tos.Symlink(\"a\", \"b\")\n\tos.Link(\"a\", \"b\")\n\tsyscall.Symlink(\"a\", \"b\")\n\tsyscall.Link(\"a\", \"b\")\n}\n",
			[]string{"9 os.Symlink", "10 os.Link", "11 syscall.Symlink", "12 syscall.Link"}},
		{"go, another name", "a/x_test.go", "package a\n\nimport o \"os\"\n\nfunc f() { o.Symlink(\"a\", \"b\") }\n", []string{"5 os.Symlink"}},
		{"go, dot import", "a/x_test.go", "package a\n\nimport . \"os\"\n\nfunc f() { Symlink(\"a\", \"b\") }\n", []string{"5 os.Symlink"}},
		{"go, none", "a/x_test.go", "package a\n\nimport \"os\"\n\n// os.Symlink(a, b)\nfunc f() {\n\tos.WriteFile(\"a\", nil, 0)\n\t_ = \"os.Symlink(a, b); ln -s a b\"\n\tx.Symlink()\n}\n", nil},
		{"go, not parsed", "a/x_test.go", "package a\n\nfunc {\n\tos.Symlink(a, b)\n", nil},
		{"go, outside a test", "a/x.go", "package a\n\nimport \"os\"\n\nfunc f() { os.Symlink(\"a\", \"b\") }\n", nil},
		{"go, testkit", "a/testkit/k.go", "package k\n\nimport \"os\"\n\nfunc f() { os.Link(\"a\", \"b\") }\n", []string{"5 os.Link"}},
		{"python", "tests/test_x.py", "def test_x(p):\n    p.symlink_to('a')\n    p.hardlink_to('a')\n    os.symlink('a', 'b')\n    os.link('a', 'b')\n",
			[]string{"2 .symlink_to", "3 .hardlink_to", "4 os.symlink", "5 os.link"}},
		{"python, none", "tests/test_x.py", "# os.symlink(a, b)\nx = 'os.symlink(a, b)'\n\"\"\"\np.symlink_to(a)\n\"\"\"\nshutil.copy(a, b)  # not os.link(a, b)\n", nil},
		{"python, conftest", "src/conftest.py", "os.symlink(a, b)\n", []string{"1 os.symlink"}},
		{"javascript", "a/x.test.js", "const fs = require('fs')\nfs.symlinkSync(a, b)\nfs.promises.link(a, b)\nrequire('node:fs').linkSync(a, b)\n",
			[]string{"2 fs.symlinkSync", "3 fs.link", "4 fs.linkSync"}},
		{"typescript, imported names", "a/x.spec.ts", "import {\n  symlink,\n  link as hard,\n} from 'node:fs/promises'\nimport * as disk from \"fs\"\nawait symlink(a, b)\nawait hard(a, b)\ndisk.symlinkSync(a, b)\n",
			[]string{"6 fs.symlink", "7 fs.link", "8 fs.symlinkSync"}},
		{"javascript, none", "a/x.test.mjs", "import fs from 'fs'\n// fs.symlinkSync(a, b)\n/*\nfs.link(a, b)\n*/\nconst s = 'fs.symlink(a, b)'\nlink(a)\nrouter.link(a)\nfs.copyFileSync(a, b)\n", nil},
		{"shell", "tests/a.sh", "ln -s a b\n  cd x && ln -sfn a b\nif true; then ln --symbolic a b; fi\nsudo ln -f -s a b\n",
			[]string{"1 ln -s", "2 ln -s", "3 ln -s", "4 ln -s"}},
		{"shell, none", "tests/a.bash", "# ln -s a b\necho \"ln -s a b; ln -s c d\"\ncp a b\nln a b\nln a b; ls -s\n", nil},
		{"cmd", "tests/a.cmd", "MKLINK a b\ncmd /c mklink /D a b\nrem mklink a b\n:: mklink a b\necho mklink\n", []string{"1 mklink", "2 mklink"}},
		{"powershell", "tests/a.ps1", "new-item -itemtype symboliclink -path a -target b\nNew-Item -Path a -ItemType \"HardLink\" -Value b\n# mklink a b\n<#\nmklink a b\n#>\nNew-Item -ItemType Directory a\n",
			[]string{"1 New-Item -ItemType SymbolicLink", "2 New-Item -ItemType HardLink"}},
		{"script outside a test", "tools/a.sh", "ln -s a b\n", nil},
		{"planted", "tests/testdata/a.sh", "ln -s a b\n", nil},
	} {
		x, tree := proseWorld(t, "", "")
		if err := tree.Seed(c.p, []byte(c.text)); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		found, _, err := newRun(x).checkFile("", c.p, false)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var got []string
		for _, f := range found {
			if f.Rule != noLinkRule {
				continue
			}
			if f.Severity != "error" || f.Remedy == "" {
				t.Errorf("%s: %+v", c.name, f)
			}
			got = append(got, fmt.Sprintf("%d %s", f.Line, strings.TrimSuffix(f.Cause, " makes a link")))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q; want %q", c.name, got, c.want)
		}
	}
}

// A link that stood at the last push is a warning, so that a project with work in it can push; a new one is an error.
func TestAnOldLinkIsAWarning(t *testing.T) {
	const p, old = "tests/a.sh", "ln -s a b\n"
	x := ruleWorld(t, map[string]string{p: old, "se.yaml": "{}\n"})
	if err := x.VCS.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if err := x.Files.(*files.Fake).Seed(p, []byte(old+"ln -s c d\n")); err != nil {
		t.Fatal(err)
	}
	found, _, err := newRun(x).checkFile("", p, false)
	if err != nil || len(found) != 2 || found[0].Severity != "warning" || found[1].Severity != "error" {
		t.Fatalf("%+v %v", found, err)
	}
}
