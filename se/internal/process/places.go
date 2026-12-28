package process

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
	wstate "se/internal/work/state"
	processfiles "se/process"
)

// OutputsKey is the setting in se.yaml that names where the outputs of steps stand in this project: "2.1 = stories/, 3.2 =
// docs/requirements.md". A step that it does not name has the place of the installed process.
const OutputsKey = "process.outputs"

// records are the places in docs/ where SE keeps what it writes itself: no output of a step.
var records = []string{"docs/changes/", "docs/decisions/", "docs/manifest.md", "docs/raid.md", "docs/retros/", "docs/scripts/"}

// InstalledFor gives the installed process as the project of f and g has it: of its size, with its places for the outputs. A
// place that cannot be is a finding at se.yaml, and the process does not load: else a step would look for its output where the
// person does not write it.
func InstalledFor(f sio.Files, g wstate.Git) (*Model, []msg.Finding) {
	m, fs := Installed(SizeOf(f, g))
	if hasError(fs) {
		return m, fs
	}
	if bad := m.place(outputsSet(f)); len(bad) > 0 {
		return &Model{}, append(fs, bad...)
	}
	return m, fs
}

// OwnPlaces gives the finding of a project that has a process of its own and sets places for the installed one: SE says it,
// else the setting would do nothing in silence.
func OwnPlaces(f sio.Files) []msg.Finding {
	if outputsSet(f) == "" {
		return nil
	}
	return []msg.Finding{finding(ruleModel, settings.ProjectFile, 0, OutputsKey+": this project has its own process in "+ModelDir+
		"/, and this setting moves the outputs of the installed one only", "one place says where an output stands",
		"write the place in owns of the step in "+ModelDir+"/, and take "+OutputsKey+" out of "+settings.ProjectFile)}
}

// outputsSet gives the text of the setting in the se.yaml of f, "" for none. A map or a list gives its keys and values as YAML has
// them: place refuses it, for it names no step with a place.
func outputsSet(f sio.Files) string {
	b, err := f.Read(settings.ProjectFile)
	if err != nil {
		return ""
	}
	es, _ := settings.ParseProject(b)
	for _, k := range slices.Sorted(maps.Keys(es)) {
		if strings.HasPrefix(k, OutputsKey+".") {
			return strings.TrimPrefix(k, OutputsKey+".") + ": " + fmt.Sprint(es[k].Value)
		}
	}
	v := es[OutputsKey].Value
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v)) // YAML reads "2.1" alone as a number: no place, and SE says so
}

// full gives the full process as it is installed.
func full() *Model {
	m, _ := Load(processfiles.Full)
	return m
}

// place puts the outputs of the steps of m where the setting says. Each place of the process that names the old one follows:
// what a step owns, takes and must hold, and the outputs that it answers.
func (m *Model) place(set string) []msg.Finding {
	bad := func(cause, remedy string) []msg.Finding {
		return []msg.Finding{finding(ruleModel, settings.ProjectFile, 0, OutputsKey+": "+cause,
			"a step and the file or folder of its output, such as 2.1 = stories/, with a comma between two", remedy)}
	}
	if set == "" {
		return nil
	}
	moved := map[string]string{} // the old place -> the new one
	for _, part := range strings.FieldsFunc(set, func(r rune) bool { return r == ',' || r == '\n' }) {
		if strings.TrimSpace(part) == "" {
			continue
		}
		id, to, ok := strings.Cut(part, "=")
		id, to = strings.TrimSpace(id), strings.TrimSpace(to)
		if !ok || id == "" || to == "" {
			return bad(fmt.Sprintf("%q names no step with a place", strings.TrimSpace(part)), `write one text: "2.1 = stories/, 3.2 = docs/requirements.md"`)
		}
		i := slices.IndexFunc(m.uses, func(u Use) bool { return u.ID == id })
		if i < 0 && slices.ContainsFunc(full().uses, func(u Use) bool { return u.ID == id }) {
			return bad("this project has the small process, and only the full one has a step "+id, "take "+id+" out, or set "+SizeKey+" to "+Full)
		}
		if i < 0 {
			var ids []string
			for _, u := range m.uses {
				ids = append(ids, u.ID)
			}
			return bad("the process has no step "+id, "name "+strings.Join(cli.Closest(id, ids), " or "))
		}
		if len(m.uses[i].Owns) != 1 {
			return bad(id+" has more than one place for its output: "+strings.Join(m.uses[i].Owns, ", "), "take "+id+" out")
		}
		to, why := placeOf(to)
		if why != "" {
			return bad(id+": "+why, "name a file or a folder of the project")
		}
		from := m.uses[i].Owns[0]
		if _, twice := moved[from]; twice {
			return bad(id+" stands there twice", "keep one of the two")
		}
		moved[from] = to
	}
	put := func(p string) string {
		if to, ok := moved[p]; ok {
			return to
		}
		return p
	}
	uses := m.Uses()
	owner := map[string]string{} // a place -> the step that owns it
	for i := range uses {
		u := &uses[i]
		for j := range u.Owns {
			u.Owns[j] = put(u.Owns[j])
			for _, p := range slices.Sorted(maps.Keys(owner)) {
				if owner[p] != u.ID && oneIn(p, u.Owns[j]) {
					return bad(fmt.Sprintf("%s and %s have their outputs in one place: %s and %s", owner[p], u.ID, p, u.Owns[j]),
						"give each step a file or a folder of its own")
				}
			}
			owner[u.Owns[j]] = u.ID
		}
		for j := range u.Inputs {
			u.Inputs[j] = put(u.Inputs[j])
		}
		u.Holds = slices.Clone(u.Holds)
		for j := range u.Holds {
			h := &u.Holds[j]
			h.In, h.Command = put(h.In), put(h.Command)
			h.Names = slices.Clone(h.Names)
			for k := range h.Names {
				h.Names[k].From = put(h.Names[k].From)
			}
		}
	}
	m.uses = uses
	return nil
}

// placeOf gives the place p of a person as the process writes it: a folder ends in "/". A name with no ending is a folder.
// why says why it can be none.
func placeOf(p string) (place, why string) {
	folder := strings.HasSuffix(p, "/") || path.Ext(p) == ""
	clean := path.Clean(p)
	low := strings.ToLower(clean) // .GIT is .git on Windows and macOS
	parts := strings.Split(low, "/")
	top := parts[0]
	switch {
	case strings.ContainsAny(p, `\*?:"<>|`) || strings.HasPrefix(p, "~") || strings.ContainsFunc(p, unicode.IsControl) || path.IsAbs(clean) || sio.Drive(p):
		return "", p + " is no path in the project, with / between its parts"
	case clean == "." || top == "..":
		return "", p + " is not below the folder of the project"
	case top == ModelDir || low == settings.ProjectFile || low == "agents.md" || low == "claude.md" ||
		slices.ContainsFunc(parts, func(d string) bool { return strings.HasPrefix(d, ".") || slices.Contains(wstate.Junk(), d) }):
		return "", p + " belongs to SE, to Git or to another tool"
	}
	if folder {
		clean += "/"
	}
	for _, r := range records {
		if oneIn(r, clean) {
			return "", "SE keeps its records in " + r + ", and " + clean + " would take them in"
		}
	}
	return clean, ""
}

// oneIn says whether one of two owned paths is the other or lies in it. Letter case makes no difference, as on a disk of
// Windows or macOS.
func oneIn(p, q string) bool {
	p, q = strings.ToLower(p), strings.ToLower(q)
	return wstate.OwnerOf([]string{p}, q) != "" || wstate.OwnerOf([]string{q}, p) != ""
}
