package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	sio "se/internal/io"
	"se/internal/state"
)

const (
	findingsPath   = ".se/findings.json"
	findingsFormat = "findings/1"
	owner          = "E6 Checks"
)

// Finding is one finding (C05). Severity is info, warning, error or critical (F10).
type Finding struct {
	Rule     string `json:"rule"`
	Path     string `json:"path"`
	Line     int    `json:"line,omitempty"`
	Severity string `json:"severity"`
	Cause    string `json:"cause"`
	Remedy   string `json:"remedy"`
}

type findingsFile struct {
	Format   string    `json:"format"`
	Findings []Finding `json:"findings"`
}

// open reads the open findings (C41 findings/1); none when the file is not there. A newer major is refused
// (state.Newer); an older major, or a file with no format line, is read as it is (se-002 reports the missing line).
func open(fs sio.Files) (findingsFile, error) {
	ff := findingsFile{Format: findingsFormat}
	b, err := fs.Read(findingsPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return ff, nil
	case err != nil:
		return ff, err
	}
	if err := json.Unmarshal(b, &ff); err != nil {
		return ff, fmt.Errorf("%s: %w", findingsPath, err)
	}
	if ff.Format == "" {
		return ff, nil
	}
	if err := state.CheckFormat(ff.Format, findingsFormat); err != nil {
		return ff, fmt.Errorf("%s: %w", findingsPath, err)
	}
	return ff, nil
}

// Report is what the checks of a landing found (C05): the findings of the rules run now on the changed files,
// and the open error and critical findings on them, the only ones a landing reads (F26).
type Report struct {
	Found, Blocking []Finding
}

// Count gives the number of findings of the severity.
func Count(fs []Finding, severity string) int {
	n := 0
	for _, f := range fs {
		if f.Severity == severity {
			n++
		}
	}
	return n
}

// Blocking runs the rules on the changed files at the levels in force, and reports. Findings on other files are
// not the landing's. A deleted file has no findings: its open findings are removed.
func Blocking(x sio.IO, changed []string) (Report, error) {
	var r Report
	for _, p := range changed {
		found, _, err := checkFile(x, x.Harness.Caller(x.Env).Chat, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return r, err
		}
		r.Found = append(r.Found, found...)
	}
	ff, err := open(x.Files)
	if err != nil {
		return r, err
	}
	for _, f := range ff.Findings {
		if f.Severity != "error" && f.Severity != "critical" || !slices.Contains(changed, f.Path) {
			continue
		}
		if _, err := x.Files.Read(f.Path); errors.Is(err, sio.ErrNotFound) {
			if err := keep(x.Files, f.Path, nil, nil); err != nil {
				return r, err
			}
			continue
		}
		r.Blocking = append(r.Blocking, f)
	}
	return r, nil
}

// keep puts found in the open findings in place of the open findings of path p by the rules ids; ids nil stands
// for every rule.
func keep(fs sio.Files, p string, ids []string, found []Finding) error {
	ff, err := open(fs)
	if err != nil {
		return err
	}
	kept := []Finding{}
	for _, o := range ff.Findings {
		if o.Path != p || ids != nil && !slices.Contains(ids, o.Rule) {
			kept = append(kept, o)
		}
	}
	ff.Findings = append(kept, found...)
	b, err := json.MarshalIndent(ff, "", " ")
	if err != nil {
		return err
	}
	return fs.Write(findingsPath, append(b, '\n'), owner)
}
