package shell

import (
	"strings"
	"testing"
)

// IF6.b: a command that asks GitHub's API is known by its program or its tool, and one that asks nothing is not counted.
func TestGitHub(t *testing.T) {
	for line, want := range map[string]string{
		"gh api repos/o/r/issues/7":          "gh",
		"/usr/bin/gh pr list":                "gh",
		"gh api --paginate repos/o/r/issues": "gh repeats",
		"gh run watch 12":                    "gh repeats",
		"gh pr checks 12 --watch":            "gh repeats",
		"gh --version":                       "",
		"gh auth token":                      "",
		"gh":                                 "",
		"curl -s https://api.github.com/repos/o/r":         "curl",
		"wget https://uploads.github.com/x":                "wget",
		"curl https://github.com/o/r":                      "",
		"curl https://example.org/api.github.com/x":        "",
		"node .flow/flow.html pull":                        "flow repeats",
		"node .flow/flow.html help claim":                  "",
		"node build.js":                                    "",
		"git push origin work":                             "",
		"mcp__flow__look":                                  "flow repeats",
		"mcp__flow__how":                                   "",
		"mcp__github__list_issues":                         "mcp",
		"mcp__b6be2f0a-1533__pull_request_read method=get": "mcp",
		"mcp__linear__list_issues":                         "",
	} {
		way, repeats := GitHub(strings.Fields(line))
		if repeats {
			way += " repeats"
		}
		if way != want {
			t.Errorf("%s: %q, want %q", line, way, want)
		}
	}
	for line, want := range map[string]bool{"while true; do gh api x; sleep 1; done": true, "until gh run view 1; do sleep 5; done": true,
		"cd a && watch gh pr list": true, "gh run watch 12": true, "gh api x": false, "for n in 1 2; do gh api x/$n; done": true, "ls | xargs -n1 gh api": true, "echo meanwhile": false} {
		if got := Loops(line); got != want {
			t.Errorf("%s: %v, want %v", line, got, want)
		}
	}
}
