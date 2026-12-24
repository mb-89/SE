package state

import (
	"strings"
	"testing"

	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
)

// SE takes over the folder of hooks that its older se pre-push --on made, and says so. It never touches a folder that can be the person's:
// one with another hook, one whose script calls SE among other things, and one that this branch does not have.
//
// serves: F26.d
func TestOnlyTheFolderOfSEIsTakenOver(t *testing.T) {
	const older = "#!/bin/sh\n# Git runs this before each push. It asks SE, which stops a push to the default branch or the release branch while an error\n" +
		"# is open, and a push of private data to a public host. It holds no rule itself. Switched on in this clone by: se pre-push --on\n" +
		"# Off again: git config --unset core.hooksPath\n" +
		"if [ -n \"$SE_PUSH\" ]; then exit 0; fi # SE pushes, and has checked\n" +
		"unchecked() {\n  echo \"se: pre-push: $1; the push goes unchecked\" >&2\n  exit 0\n}\n" +
		"command -v se >/dev/null 2>&1 || unchecked \"SE is not installed (https://github.com/mb-89/SE)\"\n" +
		"se pre-push -h </dev/null >/dev/null 2>&1 || unchecked \"the installed SE is older than this hook (RUNME setup install)\"\n" +
		"se pre-push \"$1\" --refs -\ncase $? in\n0) exit 0 ;;\n2) exit 2 ;; # a refusal, the only answer that stops a push\n*) unchecked \"SE failed\" ;;\nesac\n"
	for name, c := range map[string]struct {
		folder string
		hooks  map[string]string
		says   string
		moved  bool
	}{
		"the script of SE":                       {".githooks", map[string]string{"pre-push": older}, "SE moved its check", true},
		"the same with the line ends of Windows": {".githooks", map[string]string{"pre-push": strings.ReplaceAll(older, "\n", "\r\n")}, "SE moved its check", true},
		"the script of SE and a lint":            {".githooks", map[string]string{"pre-push": older, "pre-commit": "make lint\n"}, "", false},
		"tests of the person, then SE":           {".githooks", map[string]string{"pre-push": "#!/bin/sh\nmake test || exit 1\nse pre-push \"$1\" --refs -\n"}, "", false},
		"a folder that is not in this branch":    {".githooks", nil, "Git looks for its hooks in .githooks, which is not in this branch", false},
		"another folder":                         {".husky", map[string]string{"pre-push": older}, "", false},
		"no folder":                              {"", map[string]string{"pre-push": older}, "", false},
	} {
		tree := fakefiles.NewFake(filerules.Rules{Repo: "/w/proj"})
		g := vcs.NewFake(tree)
		_ = g.Init("main")
		_ = g.SetConfig("core.hooksPath", c.folder)
		for n, text := range c.hooks {
			_ = tree.Seed(".githooks/"+n, []byte(text))
		}
		x := doorset.IO{VCS: g, Files: tree, Install: "/h/.se"}
		says, missing := StartHooks(x, "release")
		if !strings.HasPrefix(says, c.says) || c.says == "" && says != "" || c.says != "" && !strings.Contains(says, "Tell the person.") {
			t.Errorf("%s: %q, want %q", name, says, c.says)
		}
		folder, on := g.Config("core.hooksPath"), g.Config("se.pre-push") == "true"
		if on != c.moved || (folder == "") != (c.moved || c.folder == "") {
			t.Errorf("%s: the folder is %q now, and the check is on: %v", name, folder, on)
		}
		if (missing == "") != (c.moved || c.folder == "") {
			t.Errorf("%s: missing %q", name, missing)
		}
	}
}
