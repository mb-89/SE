package checks

import (
	"bytes"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/learn"
)

// formatOf gives the format a file at p names, by the formats of the modules' owns: (C41, MOD1.5), or "" when no
// module owns p with a format.
func formatOf(formats map[string]string, p string) string {
	best, format := "", ""
	for k, f := range formats {
		ok := p == k || strings.HasSuffix(k, "/") && strings.HasPrefix(p, k)
		if ok && len(k) > len(best) {
			best, format = k, f
		}
	}
	return format
}

// formatLine is a format line naming %s in one of C41's forms: a TOML key, a JSON field, a front-matter line, or
// a first line `# format: ...`.
const formatLine = `(?m)(^\s*(#\s*)?format\s*[:=]\s*"?|"format"\s*:\s*")%s/[0-9]+`

// noFormat is se-002 (C41 error 1): a file SE writes that has no format line naming its format. Other tools have a
// modules.yaml too.
func noFormat(formats map[string]string, p string, b []byte) []Finding {
	f := formatOf(formats, p)
	name, _, _ := strings.Cut(f, "/")
	if p == modulesPath && otherModules(b) || bytes.IndexByte(b, 0) >= 0 { // a picture holds no line
		return nil
	}
	if regexp.MustCompile(strings.Replace(formatLine, "%s", regexp.QuoteMeta(name), 1)).Match(b) {
		return nil
	}
	return []Finding{{Line: 1, Cause: "no format line; " + f + " required", Remedy: "add the format line of " + f + " at the top of " + p}}
}

// StoredRule is the rule of a file that SE stores and that holds an entry its template does not allow (PS2.8).
const StoredRule = "se-010"

// stored gives for each path that StoredRule reads the function that names what is wrong in the file.
func stored() map[string]func(b []byte) ([]learn.Problem, error) {
	return map[string]func(b []byte) ([]learn.Problem, error){learn.RaidPath: learn.RaidProblems}
}

// wrongStored is se-010: each wrong entry of a stored file. A template that SE cannot read is a finding too: the entries of
// the file are not checked then.
func wrongStored(_ sio.IO, _ *checkRun, p string, b []byte) []Finding {
	ps, err := stored()[p](b)
	if err != nil {
		return []Finding{{Line: 1, Cause: "SE cannot check the entries: " + err.Error(), Remedy: "RUNME setup repair"}}
	}
	var out []Finding
	for _, x := range ps {
		out = append(out, Finding{Line: x.Line, Cause: x.Cause, Remedy: x.Remedy})
	}
	return out
}
