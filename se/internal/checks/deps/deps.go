// Package deps is the dependency check (DEP2): SE's go.mod holds no module that nothing uses (chk-007) and no two
// direct modules that do the same job (chk-008).
package deps

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The rules of the findings.
const (
	TidyRule      = string(errid.DepTidy)
	DuplicateRule = string(errid.DepDuplicate)
)

const goMod = "go.mod"

// job is one row of the job table (DEP2 P1): the modules that do the same job. Each entry is a module path
// without its major version.
type job struct {
	name    string
	modules []string
}

// jobs is the job table. Only direct requirements count, so a library that a module brings on its own is no finding.
func jobs() []job {
	return []job{
		{"YAML", []string{"gopkg.in/yaml", "go.yaml.in/yaml", "github.com/goccy/go-yaml", "sigs.k8s.io/yaml"}},
		{"JSON schema", []string{"github.com/santhosh-tekuri/jsonschema", "github.com/xeipuuv/gojsonschema",
			"github.com/qri-io/jsonschema", "github.com/invopop/jsonschema"}},
		{"HTTP routing", []string{"github.com/gorilla/mux", "github.com/go-chi/chi", "github.com/julienschmidt/httprouter",
			"github.com/labstack/echo", "github.com/gin-gonic/gin"}},
		{"CLI flags", []string{"github.com/spf13/cobra", "github.com/urfave/cli", "github.com/alecthomas/kong",
			"github.com/jessevdk/go-flags", "github.com/spf13/pflag"}},
	}
}

// version is the major version at the end of a module path: /v3, or .v3 after gopkg.in names.
var version = regexp.MustCompile(`(/v[0-9]+|\.v[0-9]+)$`)

// base gives the module path without its major version.
func base(m string) string { return version.ReplaceAllString(m, "") }

func finding(rule, part, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{Type: "finding", V: 1, ID: rule + "@" + goMod + "#" + part, Rule: rule, Severity: "error",
		Path: goMod, Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}

// Duplicates gives one chk-008 finding for each row of the job table that holds two or more modules that go.mod
// requires directly (no "// indirect").
func Duplicates(gomod []byte) []msg.Finding {
	direct := directs(gomod)
	var out []msg.Finding
	for _, j := range jobs() {
		var in []string
		for _, m := range direct {
			if slices.Contains(j.modules, base(m)) {
				in = append(in, m)
			}
		}
		if len(in) < 2 {
			continue
		}
		out = append(out, finding(DuplicateRule, j.name,
			"go.mod requires "+strings.Join(in, " and ")+" directly, and both do the job: "+j.name,
			"one direct module for each job, so that SE keeps one way to do it",
			"move the code to one of them ("+strings.Join(in, ", ")+") and drop the others from go.mod, or change the job table in se/internal/checks/deps/deps.go"))
	}
	return out
}

// directs gives the modules go.mod requires without "// indirect", in file order.
func directs(gomod []byte) []string {
	var out []string
	inBlock := false
	for _, l := range strings.Split(string(gomod), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "require (":
			inBlock = true
			continue
		case inBlock && l == ")":
			inBlock = false
			continue
		}
		if !inBlock {
			rest, ok := strings.CutPrefix(l, "require ")
			if !ok || strings.HasPrefix(rest, "(") {
				continue
			}
			l = rest
		}
		code, comment, _ := strings.Cut(l, "//")
		f := strings.Fields(code)
		if len(f) < 2 || strings.HasPrefix(strings.TrimSpace(comment), "indirect") {
			continue
		}
		out = append(out, f[0])
	}
	return out
}

// change is what go mod tidy does to the requirement of one module.
type change struct {
	module      string
	gone, added bool // a line of the module goes, a line comes
	indirect    bool // the line that comes (or the one that goes, with no new one) is marked indirect
}

// Tidy runs `go mod tidy -diff` through the programs door p, which stands in the module's folder, and gives one
// chk-007 finding for each module whose requirement it would remove, add or re-mark. Go runs sealed, so the module
// cache answers. env gives the PATH to find Go. No Go on the machine gives one information finding: the check is skipped. A Go that fails for
// another cause is an error.
func Tidy(p sio.Programs, env map[string]string) ([]msg.Finding, error) {
	if !p.OnPath("go", env) {
		return []msg.Finding{{Type: "finding", V: 1, ID: TidyRule + "@" + goMod + "#skipped", Rule: TidyRule,
			Severity: "information", Path: goMod, Cause: "Go is not installed: the dependency check is skipped",
			Expectation: "Go runs go mod tidy -diff on go.mod", Remedy: "install Go, then run the check again",
			Link: "se help " + TidyRule}}, nil
	}
	r, err := p.Sealed("go", []string{"mod", "tidy", "-diff"}, "")
	if err != nil {
		return nil, err
	}
	switch r.Exit {
	case 0:
		return nil, nil
	case 1:
		if !strings.Contains(r.Stdout, "\n+++ ") && !strings.HasPrefix(r.Stdout, "+++ ") {
			return nil, fmt.Errorf("go mod tidy -diff exited 1 with no diff: %s", strings.TrimSpace(r.Stderr))
		}
	default:
		return nil, fmt.Errorf("go mod tidy -diff failed (exit %d): %s", r.Exit, strings.TrimSpace(r.Stderr))
	}
	var out []msg.Finding
	for _, c := range changes(r.Stdout) {
		out = append(out, tidyFinding(c))
	}
	return out, nil
}

// changes reads the +/- lines of the diff of go.mod, one change for each module, in the order of the diff.
func changes(diff string) []change {
	var order []string
	by := map[string]*change{}
	for _, l := range strings.Split(diff, "\n") {
		if strings.HasPrefix(l, "---") || strings.HasPrefix(l, "+++") || len(l) < 2 || (l[0] != '-' && l[0] != '+') {
			continue
		}
		code, comment, _ := strings.Cut(l[1:], "//")
		f := strings.Fields(code)
		if len(f) < 2 {
			continue // a line of go, module, a bracket
		}
		if f[0] == "require" {
			f = f[1:]
		}
		c := by[f[0]]
		if c == nil {
			c = &change{module: f[0]}
			by[f[0]] = c
			order = append(order, f[0])
		}
		ind := strings.HasPrefix(strings.TrimSpace(comment), "indirect")
		if l[0] == '-' {
			c.gone = true
			if !c.added {
				c.indirect = ind
			}
		} else {
			c.added, c.indirect = true, ind
		}
	}
	out := make([]change, 0, len(order))
	for _, m := range order {
		out = append(out, *by[m])
	}
	return out
}

func tidyFinding(c change) msg.Finding {
	var cause, remedy string
	switch {
	case c.gone && c.added && c.indirect:
		cause = c.module + " is required directly, but only a module it brings uses it: it must be marked indirect"
	case c.gone && c.added:
		cause = c.module + " is marked indirect, but SE's own code imports it: it is direct"
	case c.gone:
		cause = c.module + " is unused: nothing in SE imports it"
	default:
		cause = c.module + " is missing from go.mod: SE's code needs it"
	}
	remedy = "run go mod tidy, or drop the import that is not needed"
	if c.gone && !c.added {
		remedy = "run go mod tidy to drop " + c.module + " from go.mod"
	}
	return finding(TidyRule, c.module, cause, "go mod tidy leaves go.mod as it is", remedy)
}
