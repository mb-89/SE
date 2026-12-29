package install

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
)

// This file says on which systems the release was tested (F1.d). A system is an operating system with its version.

//go:embed release/tested-on
var testedOn string

// TestedOn gives the systems the suites of the installed release ran on (C01 use 4), as "<os> <version>".
func TestedOn() []string {
	var out []string
	for l := range strings.Lines(testedOn) {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// Tested says whether the list on has the system name with its version: "linux Ubuntu 26.04" covers 26.04.1 and not 26.10. An entry with
// no version covers none.
func Tested(name, version string, on []string) bool {
	is := strings.ToLower(name + " " + version)
	return slices.ContainsFunc(on, func(e string) bool {
		e = strings.ToLower(e)
		return strings.HasPrefix(e, strings.ToLower(name)+" ") && (is == e || strings.HasPrefix(is, e+".") || strings.HasPrefix(is, e+" "))
	})
}

// Untested gives one warning for a project on a system that the release was not tested on, and closes it once a release was tested there.
// Work goes on: where the system is not known it says nothing.
func Untested(x sio.IO) []api.Finding {
	if x.OS == nil {
		return nil
	}
	name, version, err := x.OS.Name()
	if err != nil {
		return nil
	}
	rule, at, on := string(errid.SystemUntested), strings.TrimSpace("system/"+name+" "+version), TestedOn()
	r, _ := api.Call(x, "E6.open_findings", json.RawMessage(`{"rule": "`+rule+`"}`))
	kept, _ := r.([]api.Finding)
	open := slices.ContainsFunc(kept, func(f api.Finding) bool { return f.Path == at })
	switch tested := Tested(name, version, on); {
	case tested && open:
		return []api.Finding{api.Closed(rule, at)}
	case tested || open: // the person saw the warning once
		return nil
	}
	return []api.Finding{{Rule: rule, Path: at, Severity: "warning",
		Cause:  "SE runs on " + version + " (" + name + "); this release was tested on " + strings.Join(on, ", "),
		Remedy: "none needed to go on: work goes on; report what does not work to the SE maintainers"}}
}
