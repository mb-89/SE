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
// docs/requirements.md". A step that it does not name has the place of the installed process. A place can be a part of a file, by its
// heading: "2.1 = SPEC.md#1. Stories".
const OutputsKey = "process.outputs"

// records are the places in docs/ where SE keeps what it writes itself: no output of a step.
var records = []string{"docs/changes/", "docs/decisions/", "docs/manifest.md", "docs/raid.md", "docs/retros/", "docs/scripts/"}

// InstalledFor gives the installed process as the project of f and g has it: of its size, with its places for the outputs. A
// place that cannot be is a warning at se.yaml, and that step keeps the usual one: the work goes on.
func InstalledFor(f sio.Files, g wstate.Git) (*Model, []msg.Finding) {
	m, fs := Installed(SizeOf(f, g))
	if hasError(fs) {
		return m, fs
	}
	return m, append(fs, m.place(outputsSet(f))...)
}

// PlaceFaults gives what is wrong with the places that the project sets, for the answer of a step: a place that cannot be, two
// steps at one place, and a file that has not the heading that the setting names.
func PlaceFaults(f sio.Files, g wstate.Git) []msg.Finding {
	if outputsSet(f) == "" {
		return nil
	}
	if files, err := ModelFiles(f); err == nil && len(files) > 0 {
		return OwnPlaces(f)
	}
	m, fs := InstalledFor(f, g)
	seen := map[string]bool{}
	for _, u := range m.uses {
		for _, o := range u.Owns {
			file, heading := wstate.PlaceOf(o)
			b, err := f.Read(file)
			if heading == "" || seen[o] || err != nil { // a file that is not there yet is for the step to write
				continue
			}
			seen[o] = true
			text := strings.ReplaceAll(string(b), "\r\n", "\n")
			body, from, ok := wstate.Below(text, heading)
			if n := wstate.Headings(text, heading); n > 1 {
				fs = append(fs, placeFault(fmt.Sprintf("%s: %s has the heading %q %d times, and the first counts", u.ID, file, heading, n), "give each of them a name of its own"))
			}
			for _, v := range m.uses { // a part in a part: a change in the inner one opens both
				for _, p := range v.Owns {
					in, name := wstate.PlaceOf(p)
					if _, at, there := wstate.Below(text, name); v.ID != u.ID && in == file && name != "" && there && ok && at > from && at <= from+strings.Count(body, "\n") {
						fs = append(fs, placeFault(fmt.Sprintf("%s: the part %q of %s holds the part %q of %s, so a change there opens both", u.ID, heading, file, name, v.ID),
							"take a heading that holds the output of one step only"))
					}
				}
			}
			if !ok {
				fs = append(fs, placeFault(fmt.Sprintf("%s: %s has no heading %q, so the step finds nothing there", u.ID, file, heading),
					"write the heading in "+file+", or name the one that is there"))
			}
		}
	}
	return ofPlaces(fs)
}

// placeFault is a warning on the setting of the places.
func placeFault(cause, remedy string) msg.Finding {
	x := finding(ruleModel, settings.ProjectFile, 0, OutputsKey+": "+cause,
		"a step and the file, the folder or the part of a file of its output, such as 2.1 = stories/, with a comma between two", remedy)
	x.Severity = "warning"
	return x
}

// OwnPlaces gives the finding of a project that has a process of its own and sets places for the installed one: SE says it,
// else the setting would do nothing in silence.
func OwnPlaces(f sio.Files) []msg.Finding {
	if outputsSet(f) == "" {
		return nil
	}
	return []msg.Finding{placeFault("this project has its own process in "+ModelDir+"/, and this setting moves the outputs of the installed one only: SE passes it over",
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

// together gives a warning for each step that moved to a place of another step. moved has the new places.
func (m *Model) together(moved map[string]string) (out []msg.Finding) {
	said := map[string]bool{}
	for _, u := range m.uses {
		if len(u.Owns) != 1 || !slices.Contains(slices.Collect(maps.Values(moved)), u.Owns[0]) {
			continue
		}
		var with []string
		for _, o := range m.uses {
			if o.ID != u.ID && !said[o.ID] && slices.ContainsFunc(o.Owns, func(p string) bool { return oneIn(p, u.Owns[0]) }) {
				with = append(with, o.ID)
			}
		}
		if said[u.ID] = true; len(with) > 0 {
			out = append(out, placeFault(u.ID+" and "+strings.Join(with, ", ")+" have their outputs in one place, "+u.Owns[0]+": a change there opens each of them",
				`give each step a place of its own, or a part of the file: "`+u.ID+` = SPEC.md#<heading>"`))
		}
	}
	return out
}

// full gives the full process as it is installed.
func full() *Model {
	m, _ := Load(processfiles.Full)
	return m
}

// place puts the outputs of the steps of m where the setting says. Each place of the process that names the old one follows:
// what a step owns, takes and must hold, and the outputs that it answers.
func (m *Model) place(set string) (out []msg.Finding) {
	moved := map[string]string{} // the old place -> the new one
	for _, part := range entries(set) {
		id, to, ok := strings.Cut(part, "=")
		id, to = strings.TrimSpace(id), strings.TrimSpace(to)
		bad := func(cause, remedy string) { out = append(out, placeFault(cause, remedy)) }
		if !ok || id == "" || to == "" {
			bad(fmt.Sprintf("%q names no step with a place: SE passes it over", strings.TrimSpace(part)), `write one text: "2.1 = stories/, 3.2 = docs/requirements.md"`)
			continue
		}
		i := slices.IndexFunc(m.uses, func(u Use) bool { return u.ID == id })
		if i < 0 && slices.ContainsFunc(full().uses, func(u Use) bool { return u.ID == id }) {
			bad("this project has the small process, and only the full one has a step "+id+": SE passes it over", "take "+id+" out, or set "+SizeKey+" to "+Full)
			continue
		}
		if i < 0 {
			var ids []string
			for _, u := range m.uses {
				ids = append(ids, u.ID)
			}
			bad("the process has no step "+id+": SE passes it over", "name "+strings.Join(cli.Closest(id, ids), " or "))
			continue
		}
		if len(m.uses[i].Owns) != 1 {
			bad(id+" has more than one place for its output, and keeps them: "+strings.Join(m.uses[i].Owns, ", "), "take "+id+" out")
			continue
		}
		from := m.uses[i].Owns[0]
		to, why := placeOf(to)
		if why != "" {
			bad(id+": "+why+"; SE takes "+from+" for "+id, "name a file or a folder of the project")
			continue
		}
		if first, twice := moved[from]; twice {
			bad(id+" stands there twice: SE takes "+first, "keep one of the two")
			continue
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
	for i := range uses {
		u := &uses[i]
		for j := range u.Owns {
			u.Owns[j] = put(u.Owns[j])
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
	out = append(out, m.together(moved)...)
	for i := range out {
		out[i].ID += fmt.Sprintf(".%d", i+1) // each finding has an ID of its own
	}
	return out
}

// entries gives the entries of the setting: a comma or a new line stands between two. A heading may have commas of its own: what
// names no step after one belongs to it.
func entries(set string) (out []string) {
	for _, l := range strings.Split(set, "\n") {
		for i, part := range strings.Split(l, ",") {
			switch {
			case i > 0 && !strings.Contains(part, "=") && strings.TrimSpace(part) != "" && len(out) > 0 && strings.Contains(out[len(out)-1], "#"):
				out[len(out)-1] += "," + part
			case strings.TrimSpace(part) != "":
				out = append(out, part)
			}
		}
	}
	return out
}

// placeOf gives the place p of a person as the process writes it: a folder ends in "/". A name with no ending is a folder.
// why says why it can be none.
func placeOf(p string) (place, why string) {
	if file, heading, ok := strings.Cut(p, "#"); ok {
		file, heading = strings.TrimSpace(file), strings.TrimSpace(strings.TrimLeft(heading, "# "))
		if at, why := placeOf(file); why != "" {
			return "", why
		} else if heading == "" || path.Ext(at) != ".md" {
			return "", p + " names no heading of a Markdown file"
		} else {
			return at + "#" + heading, ""
		}
	}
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
	pf, ph := wstate.PlaceOf(p)
	if qf, qh := wstate.PlaceOf(q); pf == qf && ph != "" && qh != "" {
		return ph == qh // two parts of one file
	} else {
		p, q = pf, qf
	}
	return wstate.OwnerOf([]string{p}, q) != "" || wstate.OwnerOf([]string{q}, p) != ""
}
