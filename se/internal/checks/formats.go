package checks

import (
	"bytes"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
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

// RaidGate gives the first thing that the template does not allow in the text of the entry at p (raid.Gate).
func RaidGate(p, text string) (cause, remedy string) {
	for _, f := range wrongEntry(sio.IO{}, nil, p, []byte(text)) {
		return f.Cause, f.Remedy
	}
	return "", ""
}

// wrongEntry is chk-116: what items.EntryFindings says of an entry of the register, which se raid or a person writes.
func wrongEntry(_ sio.IO, _ *checkRun, p string, b []byte) []Finding {
	var out []Finding
	for _, f := range items.EntryFindings(p, b) {
		out = append(out, old(f))
	}
	return out
}
