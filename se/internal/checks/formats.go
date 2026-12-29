package checks

import (
	"bytes"
	"regexp"
	"strings"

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

// noFormat is chk-038 (C41 error 1): a file SE writes that has no format line naming its format. Other tools have a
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

// stored gives the function that names what is wrong in the file p, for a path that chk-104 reads; nil for any other.
func stored(p string) func(b []byte) ([]learn.Problem, error) {
	switch {
	case p == learn.RaidPath:
		return learn.RaidProblems
	case learn.IsEntry(p):
		return func(b []byte) ([]learn.Problem, error) { return learn.EntryProblems(p, b) }
	}
	return nil
}

// wrongStored is chk-104: each wrong entry of a stored file. A template that SE cannot read is a finding too: the entries of
// the file are not checked then. A file with no format line is left to chk-038.
func wrongStored(formats map[string]string, p string, b []byte) []Finding {
	if !learn.IsEntry(p) && len(noFormat(formats, p, b)) > 0 { // the file of an entry names its template, and no format
		return nil
	}
	ps, err := stored(p)(b)
	if err != nil {
		return []Finding{{Line: 1, Cause: "SE cannot check the entries: " + err.Error(), Remedy: "RUNME setup repair"}}
	}
	var out []Finding
	for _, x := range ps {
		out = append(out, Finding{Line: x.Line, Cause: x.Cause, Remedy: x.Remedy})
	}
	return out
}
