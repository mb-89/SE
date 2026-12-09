package checks

import (
	sio "se/internal/io"

	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
)

//go:embed formats.json
var formatsData string

// formatOf gives the format a file at p names (C41's table), or "" when the table has no entry for p.
func formatOf(p string) string {
	var table map[string]string
	if json.Unmarshal([]byte(formatsData), &table) != nil {
		return ""
	}
	best, format := "", ""
	for k, f := range table {
		ok := p == k || strings.HasSuffix(k, "/") && strings.HasPrefix(p, k)
		if ok && len(k) > len(best) && k != "_" {
			best, format = k, f
		}
	}
	return format
}

// formatLine is a format line naming %s in one of C41's forms: a TOML key, a JSON field, a front-matter line, or
// a first line `# format: ...`.
const formatLine = `(?m)(^\s*(#\s*)?format\s*[:=]\s*"?|"format"\s*:\s*")%s/[0-9]+`

// noFormat is se-002 (C41 error 1): a file SE writes that has no format line naming its format.
func noFormat(_ sio.IO, p string, b []byte) []Finding {
	f := formatOf(p)
	name, _, _ := strings.Cut(f, "/")
	if regexp.MustCompile(strings.Replace(formatLine, "%s", regexp.QuoteMeta(name), 1)).Match(b) {
		return nil
	}
	return []Finding{{Line: 1, Cause: "no format line; " + f + " required", Remedy: "add the format line of " + f + " at the top of " + p}}
}
