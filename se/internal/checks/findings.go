package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	sio "se/internal/io"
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

// open reads the open findings (C41 findings/1); none when the file is not there.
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
	if ff.Format != findingsFormat {
		return ff, fmt.Errorf("%s is %s, not %s", findingsPath, ff.Format, findingsFormat)
	}
	return ff, nil
}

// Blocking runs the rules on the changed files at the levels in force, and answers their open error and critical
// findings: the only ones a landing reads (C05, F26). Findings on other files are not the landing's. A deleted file
// has no findings: its open findings are removed.
func Blocking(x sio.IO, changed []string) ([]Finding, error) {
	for _, p := range changed {
		if _, _, err := checkFile(x, x.Harness.Caller(x.Env).Chat, p); err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
	}
	ff, err := open(x.Files)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, f := range ff.Findings {
		if f.Severity != "error" && f.Severity != "critical" || !slices.Contains(changed, f.Path) {
			continue
		}
		if _, err := x.Files.Read(f.Path); errors.Is(err, sio.ErrNotFound) {
			if err := keep(x.Files, f.Path, nil, nil); err != nil {
				return nil, err
			}
			continue
		}
		out = append(out, f)
	}
	return out, nil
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
