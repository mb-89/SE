package items

// This file is the check of an entry of the RAID register (chk-116). The checks run it on the saved file, and an editor on
// the text that a person writes now.

import (
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

// RuleEntry is the rule of an entry of the RAID register.
const RuleEntry = string(errid.StoredEntry)

// IsEntry says whether p can be an entry of the RAID register, a file of its own such as raid/R1.md.
func IsEntry(p string) bool { return path.Dir(p) == "raid" && path.Ext(p) == ".md" }

// entryName is the name of a file that is an entry by its name alone, with no template line: raid/R1.md.
var entryName = regexp.MustCompile(`^raid/[A-Z]+-?[0-9]+\.md$`)

// EntryFindings gives what the template se-std/item/raid does not allow in the text b of an entry of the register, which a person
// writes by hand. A file with another template is none, and one with no template is an entry by its name. A draft can lack what the
// template asks for. A template that SE cannot read is a finding too: the entry is not checked then.
func EntryFindings(p string, b []byte) []msg.Finding {
	f, ok := keep.Cut(b)
	var fields map[string]any
	if !IsEntry(p) || !ok || yaml.Unmarshal([]byte(f.Head), &fields) != nil {
		return nil
	}
	ref, _ := fields["template"].(string)
	if !IsRaid(ref) && (ref != "" || !entryName.MatchString(p)) {
		return nil
	}
	state := sedoc.Complete
	if fields[sedoc.StateKey] == sedoc.Draft {
		state = sedoc.Draft
	}
	delete(fields, sedoc.StateKey) // the writer of a document puts it there; it is no field of the entry
	found := func(line int, field, cause, remedy string) msg.Finding {
		f := finding(RuleEntry, RuleEntry+"@"+p+"#"+field, p, cause, "each entry of the register of risks holds what its template allows", remedy)
		f.Line = line
		return f
	}
	t, err := sedoc.Load(std.FS, "item/raid")
	if err != nil {
		return []msg.Finding{found(1, "", "SE cannot check the entry: "+err.Error(), "RUNME setup repair")}
	}
	if body := keep.LF(f.Body); state == sedoc.Complete || strings.TrimSpace(body) != "" {
		fields["body"] = sedoc.Parts(body)
	}
	lines := keyLines(f.Head)
	var out []msg.Finding
	for _, e := range t.Check(fields, state) {
		field, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		if e.Rule == sedoc.RuleMissing {
			out = append(out, found(1, field, "the entry has no "+field, "write it into the entry; se help raid template says what it holds"))
			continue
		}
		out = append(out, found(max(1, lines[field]), field, "the field "+field+" is "+e.Observed, "the template allows "+e.Allowed))
	}
	return out
}
