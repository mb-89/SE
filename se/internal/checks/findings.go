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

// keep puts found in the open findings (C41 findings/1) in place of the open findings of path p by the rules ids.
func keep(fs sio.Files, p string, ids []string, found []Finding) error {
	ff := findingsFile{Format: findingsFormat}
	b, err := fs.Read(findingsPath)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &ff); err != nil {
			return fmt.Errorf("%s: %w", findingsPath, err)
		}
		if ff.Format != findingsFormat {
			return fmt.Errorf("%s is %s, not %s", findingsPath, ff.Format, findingsFormat)
		}
	case !errors.Is(err, sio.ErrNotFound):
		return err
	}
	kept := []Finding{}
	for _, o := range ff.Findings {
		if o.Path != p || !slices.Contains(ids, o.Rule) {
			kept = append(kept, o)
		}
	}
	ff.Findings = append(kept, found...)
	b, err = json.MarshalIndent(ff, "", " ")
	if err != nil {
		return err
	}
	return fs.Write(findingsPath, append(b, '\n'), owner)
}
