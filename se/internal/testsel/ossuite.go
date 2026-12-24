package testsel

import (
	"encoding/json"
	"errors"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/io/doorset"
	"se/internal/io/osdoor"
)

// OSRule is SE's rule of the OS door's suite on an operating system the installed release was not tested on (C05).
const OSRule = string(errid.TestOs)

// OSSuite is `se test --suite os` (C19): it runs the OS door's suite against x.OS and gives the finding chk-044:
// info when every case passes, a warning that names each failed case (F40). testedOn are the operating systems
// the installed release was tested on.
func OSSuite(x doorset.IO, testedOn []string) (api.Finding, error) {
	if x.OS == nil {
		return api.Finding{}, errors.New("no OS door")
	}
	name, version, _ := x.OS.Name()
	on := strings.TrimSpace(name + " " + version)
	f := api.Finding{Rule: OSRule, Path: "os/" + name, Severity: "info",
		Cause:  "the OS door's suite passed on " + on + "; the installed release was tested on " + strings.Join(testedOn, ", "),
		Remedy: "none needed: SE works here"}
	if failed := osdoor.Suite(x.OS); len(failed) > 0 {
		f.Severity = "warning"
		f.Cause = "the OS door's suite failed on " + on + ": " + strings.Join(failed, "; ")
		f.Remedy = "report the failed cases to the SE maintainers; SE may not work right on " + name + " until they are fixed"
	}
	return f, nil
}

// OSSuiteCall is the call E7.os_suite {tested_on} (C19): the finding of OSSuite.
func OSSuiteCall(x doorset.IO, args json.RawMessage) (any, error) {
	var a struct {
		TestedOn []string `json:"tested_on"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	return OSSuite(x, a.TestedOn)
}
