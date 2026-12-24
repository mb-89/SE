package checks

import (
	"bytes"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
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
func noFormat(formats map[string]string, p string, b []byte) []store.Finding {
	f := formatOf(formats, p)
	name, _, _ := strings.Cut(f, "/")
	if p == worktree.ModulesPath && worktree.OtherModules(b) || bytes.IndexByte(b, 0) >= 0 { // a picture holds no line
		return nil
	}
	if regexp.MustCompile(strings.Replace(formatLine, "%s", regexp.QuoteMeta(name), 1)).Match(b) {
		return nil
	}
	return []store.Finding{{Line: 1, Cause: "no format line; " + f + " required", Remedy: "add the format line of " + f + " at the top of " + p}}
}

// isEntry says whether p can be an entry of the RAID register, a file of its own such as raid/R1.md.
func isEntry(p string) bool { return path.Dir(p) == "raid" && path.Ext(p) == ".md" }

// entryName is the name of a file that is an entry by its name alone, with no template line: raid/R1.md.
var entryName = regexp.MustCompile(`^raid/[A-Z]+-?[0-9]+\.md$`)

// RaidGate gives the first thing that the template does not allow in the text of the entry at p (raid.Gate).
func RaidGate(p, text string) (cause, remedy string) {
	for _, f := range wrongEntry(sio.IO{}, nil, p, []byte(text)) {
		return f.Cause, f.Remedy
	}
	return "", ""
}

// wrongEntry is chk-116: what the template se-std/item/raid does not allow in an entry of the register, which se raid or a person
// writes. A file with another template is none, and one with no template is an entry by its name. A draft can lack what the template
// asks for. A template that SE cannot read is a finding too: the entry is not checked then.
func wrongEntry(_ sio.IO, _ *checkRun, p string, b []byte) []store.Finding {
	f, ok := keep.Cut(b)
	var fields map[string]any
	if !ok || yaml.Unmarshal([]byte(f.Head), &fields) != nil {
		return nil
	}
	ref, _ := fields["template"].(string)
	if name, _ := sedoc.ItemName(ref); name != "raid" && (ref != "" || !entryName.MatchString(p)) {
		return nil
	}
	state := sedoc.Complete
	if fields[sedoc.StateKey] == sedoc.Draft {
		state = sedoc.Draft
	}
	delete(fields, sedoc.StateKey) // the writer of a document puts it there; it is no field of the entry
	t, err := sedoc.Load(std.FS, "item/raid")
	if err != nil {
		return []store.Finding{{Line: 1, Cause: "SE cannot check the entry: " + err.Error(), Remedy: "RUNME setup repair"}}
	}
	if body := keep.LF(f.Body); state == sedoc.Complete || strings.TrimSpace(body) != "" {
		fields["body"] = sedoc.Parts(body)
	}
	var out []store.Finding
	for _, e := range t.Check(fields, state) {
		field, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		found := store.Finding{Line: max(1, trace.LineOf(b, "\n"+field+":")+1), Cause: "the field " + field + " is " + e.Observed, Remedy: "the template allows " + e.Allowed}
		if e.Rule == sedoc.RuleMissing {
			found = store.Finding{Line: 1, Cause: "the entry has no " + field, Remedy: "write it into the entry; se help raid template says what it holds"}
		}
		out = append(out, found)
	}
	return out
}
