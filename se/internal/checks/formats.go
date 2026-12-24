package checks

import (
	"bytes"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/sedoc"
	"se/std"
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

// isEntry says whether p can be an entry of the RAID register, a file of its own such as raid/R1.md.
func isEntry(p string) bool { return path.Dir(p) == "raid" && path.Ext(p) == ".md" }

// wrongEntry is chk-116: what the template se-std/item/raid does not allow in an entry of the register, which a person writes by
// hand. A file with no such template is none. A template that SE cannot read is a finding too: the entry is not checked then.
func wrongEntry(_ sio.IO, _ *checkRun, p string, b []byte) []Finding {
	f, ok := keep.Cut(b)
	var fields map[string]any
	if !ok || yaml.Unmarshal([]byte(f.Head), &fields) != nil {
		return nil
	}
	ref, _ := fields["template"].(string)
	if name, _ := sedoc.ItemName(ref); name != "raid" {
		return nil
	}
	t, err := sedoc.Load(std.FS, "item/raid")
	if err != nil {
		return []Finding{{Line: 1, Cause: "SE cannot check the entry: " + err.Error(), Remedy: "RUNME setup repair"}}
	}
	fields["body"] = sedoc.Parts(keep.LF(f.Body))
	var out []Finding
	for _, e := range t.Check(fields, sedoc.Complete) {
		field, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		found := Finding{Line: max(1, lineOf(b, "\n"+field+":")+1), Cause: "the field " + field + " is " + e.Observed, Remedy: "the template allows " + e.Allowed}
		if e.Rule == sedoc.RuleMissing {
			found = Finding{Line: 1, Cause: "the entry has no " + field, Remedy: "write it into the entry; se help raid template says what it holds"}
		}
		out = append(out, found)
	}
	return out
}
