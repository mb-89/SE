package process

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/encoding/yaml"

	"se/internal/errid"
	"se/internal/msg"
	processfiles "se/process"
)

// Rules of the findings of a resolution (Q5).
const (
	ruleGuidance = string(errid.ProcessGuidance) // a note CUE refuses (error), or a note no use gets (warning)
	rulePin      = string(errid.ProcessPin)      // a use's notes differ from its pins (warning)
)

const (
	guidanceFile = "model/guidance.cue" // the embedded logic: selection, order, digests, pins (PS1.2 G1)
	guidanceDir  = "guidance"           // the notes, below the root of the guidance files
	pinsFile     = "pins.cue"           // the pins, at the root of the guidance files
)

// Note is one guidance note (PS1.2 G2): a Markdown file under guidance/ with its front matter.
type Note struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"` // "skill", "rule" or "tool"
	Description string   `json:"description"`
	Tags        []string `json:"tags"` // its folders and its front matter tags, sorted
	Path        string   `json:"path"` // below guidance/
	Digest      string   `json:"digest"`
	Text        string   `json:"text"`
}

// Resolved is one use with the guidance its tags pick: the use (with its inputs, owns, hashes and step model), its
// notes in order, and the names of the notes that differ from its pins.
type Resolved struct {
	Use
	Notes []Note   `json:"notes"`
	Drift []string `json:"drift"`
}

// Resolution is the guidance of every use of a model. It does not change after Resolve.
type Resolution struct {
	order []string
	uses  map[string]Resolved
}

// InstalledGuidance resolves the installed process of the size with the installed guidance and pins (se/process/guidance/,
// se/process/pins.cue).
func InstalledGuidance(size string) (*Resolution, []msg.Finding) {
	m, fs := Installed(size)
	r, more := Resolve(m, processfiles.Guidance)
	return r, append(fs, more...)
}

// Resolve gives each use of m the notes of fsys (guidance/**/*.md) that its tags pick, and checks them against the
// pins (pins.cue). CUE does the selection, the order, the digests and the pin check (G1); Go reads the files and the
// answer. A note CUE refuses is left out with an error; a note no use gets, and a use whose notes drift from its
// pins, give a warning. Resolve keeps no state (DEC-U46).
func Resolve(m *Model, fsys fs.FS) (*Resolution, []msg.Finding) {
	r := &Resolution{uses: map[string]Resolved{}}
	ctx := cuecontext.New()
	src, err := fs.ReadFile(processfiles.Schema, guidanceFile)
	if err != nil {
		return r, []msg.Finding{finding(ruleGuidance, guidanceFile, 0, "SE's guidance logic cannot be read: "+
			err.Error(), "the program holds its guidance logic", "install SE again")}
	}
	base := ctx.CompileBytes(src, cue.Filename("se/process/"+guidanceFile))
	tags := map[string]any{}
	for _, u := range m.uses {
		set := map[string]bool{}
		for _, t := range u.Tags {
			set[t] = true
		}
		tags[u.ID] = map[string]any{"tags": set}
	}
	base = base.FillPath(cue.ParsePath("uses"), tags)
	if b, err := fs.ReadFile(fsys, pinsFile); err == nil {
		base = base.Unify(ctx.CompileBytes(b, cue.Filename(pinsFile))).FillPath(cue.ParsePath("pinned"), true)
	}
	if err := base.Err(); err != nil {
		return r, []msg.Finding{finding(rulePin, pinsFile, 0, "the pins cannot be read: "+first(err),
			"pins: \"<use>\": \"<note>\": \"<digest>\"", "write the pins again")}
	}
	notes, out := readNotes(ctx, fsys)
	v := fillNotes(base, notes)
	if dups := duplicates(v, notes); len(dups) > 0 {
		for _, dup := range dups {
			out = append(out, finding(ruleGuidance, dup, 1, "two notes are named "+notes[dup].name(v),
				"each note has its own name", "rename one of the notes"))
			delete(notes, dup)
		}
		v = fillNotes(base, notes)
	}
	var all map[string]struct {
		Note
		Set map[string]bool `json:"set"`
	}
	var dec map[string]struct {
		Notes []struct {
			File string `json:"file"`
		} `json:"notes"`
		Drift []string `json:"drift"`
	}
	err = v.LookupPath(cue.ParsePath("notes")).Decode(&all)
	if err == nil {
		err = v.LookupPath(cue.ParsePath("resolved")).Decode(&dec)
	}
	if err != nil {
		return r, append(out, finding(ruleGuidance, guidanceDir, 0, "the guidance does not resolve: "+first(err),
			"each use resolves", "check the notes and the pins"))
	}
	for _, u := range m.uses {
		d := dec[u.ID]
		res := Resolved{Use: u, Notes: []Note{}, Drift: nonNil(d.Drift)}
		for _, k := range d.Notes {
			n := all[k.File]
			n.Tags, n.Path = slices.Sorted(maps.Keys(n.Set)), k.File
			res.Notes = append(res.Notes, n.Note)
		}
		r.order = append(r.order, u.ID)
		r.uses[u.ID] = res
		if len(res.Drift) > 0 {
			f := finding(rulePin, pinsFile, 0, u.ID+" got "+strings.Join(res.Drift, ", ")+
				" at another version than its pins", "each use gets the notes it is pinned to",
				"read the changed notes, then pin "+u.ID+" again (SE's own: "+renewPins+")")
			f.Severity, f.Step, f.ID = "warning", u.ID, f.ID+"/"+u.ID
			out = append(out, f)
		}
	}
	var orphans []string
	_ = v.LookupPath(cue.ParsePath("orphans")).Decode(&orphans)
	for _, o := range orphans {
		set, _ := v.LookupPath(cue.MakePath(cue.Str("notes"), cue.Str(o), cue.Str("set"))).Fields()
		var ts []string
		for set.Next() {
			ts = append(ts, set.Selector().Unquoted())
		}
		f := finding(ruleGuidance, o, 1, "the note "+notes[o].name(v)+" reaches no step; its tags: "+
			strings.Join(ts, ", "), "each note reaches a step that has all of its tags",
			"fix the note's tags, or delete the note")
		f.Severity = "warning"
		out = append(out, f)
	}
	return r, out
}

// noteFile is one note as read: its front matter as CUE, and its body.
type noteFile struct {
	front cue.Value
	text  string
}

// name gives the note's name as CUE has it.
func (n noteFile) name(v cue.Value) string {
	s, _ := n.front.LookupPath(cue.ParsePath("name")).String()
	return s
}

// readNotes reads the notes below guidance/, keyed by their path below it. A note CUE refuses is left out, with an
// error finding.
func readNotes(ctx *cue.Context, fsys fs.FS) (map[string]noteFile, []msg.Finding) {
	notes := map[string]noteFile{}
	var out []msg.Finding
	bad := func(rel, cause string) {
		out = append(out, finding(ruleGuidance, rel, 1, "the note "+rel+" "+cause,
			"a note is Markdown with front matter: name, description, kind (skill, rule or tool) and tags",
			"fix the note's front matter"))
	}
	schema := ctx.CompileBytes(mustRead(guidanceFile)).LookupPath(cue.ParsePath("#Note"))
	err := fs.WalkDir(fsys, guidanceDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".md" {
			return err
		}
		rel := strings.TrimPrefix(p, guidanceDir+"/")
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			bad(rel, "cannot be read: "+err.Error())
			return nil
		}
		front, body, ok := splitFront(string(b))
		if !ok {
			bad(rel, "has no front matter")
			return nil
		}
		f, err := yaml.Extract(p, front)
		if err != nil {
			bad(rel, "has front matter that is no YAML: "+first(err))
			return nil
		}
		v := ctx.BuildFile(f)
		check := schema.Unify(v).FillPath(cue.ParsePath("file"), rel).FillPath(cue.ParsePath("text"), body)
		if err := check.Validate(cue.Concrete(true), cue.All()); err != nil {
			bad(rel, "is refused: "+first(err))
			return nil
		}
		notes[rel] = noteFile{v, body}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		bad(guidanceDir, "cannot be read: "+err.Error())
	}
	return notes, out
}

// fillNotes gives base with the notes filled in, all in one fill: each FillPath evaluates the whole value again.
func fillNotes(base cue.Value, notes map[string]noteFile) cue.Value {
	all := map[string]any{}
	for rel, n := range notes {
		var front map[string]any
		_ = n.front.Decode(&front) // readNotes checked it
		front["text"] = n.text
		all[rel] = front
	}
	return base.FillPath(cue.ParsePath("notes"), all)
}

// duplicates gives the files of the notes whose name another note has too: CUE's `names` conflicts there.
func duplicates(v cue.Value, notes map[string]noteFile) []string {
	if err := v.LookupPath(cue.ParsePath("names")).Validate(cue.Concrete(true)); err == nil {
		return nil
	}
	by := map[string][]string{}
	for _, rel := range slices.Sorted(maps.Keys(notes)) {
		by[notes[rel].name(v)] = append(by[notes[rel].name(v)], rel)
	}
	var out []string
	for _, files := range by {
		if len(files) > 1 {
			out = append(out, files...)
		}
	}
	slices.Sort(out)
	return out
}

// splitFront splits a note into its YAML front matter and its body, with the blank lines before the body dropped.
func splitFront(s string) (front, body string, ok bool) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return "", "", false
	}
	front, body, ok = strings.Cut(s[4:], "\n---\n")
	if !ok {
		return "", "", false
	}
	return front, strings.TrimLeft(body, "\n"), true
}

// mustRead gives an embedded file of the schema; the build embeds it, so a miss is a broken build.
func mustRead(name string) []byte {
	b, err := fs.ReadFile(processfiles.Schema, name)
	if err != nil {
		panic(err)
	}
	return b
}

// first gives the first of CUE's errors as one line.
func first(err error) string {
	if es := cueerrors.Errors(err); len(es) > 0 {
		return strings.ReplaceAll(es[0].Error(), "\n", " ")
	}
	return err.Error()
}

// Use gives the resolved use id.
func (r *Resolution) Use(id string) (Resolved, bool) {
	u, ok := r.uses[id]
	return u, ok
}

// Uses gives every resolved use in the model's order.
func (r *Resolution) Uses() []Resolved {
	out := make([]Resolved, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.uses[id])
	}
	return out
}

// Steps gives the value steps/resolved: one step per use, in the model's order, as it is defined, with its step model
// and the text of each of its notes (AB1.4: a session gets the texts, never a file to read). A step carries
// no state: the Work queue owns the step states (work/state, WQ1.1). A gate keeps its gate state here until PS5.1:
// gates gives it per gate id, and a gate it does not name is not ready.
func (r *Resolution) Steps(gates map[string]string) []msg.Step {
	out := []msg.Step{}
	for _, u := range r.Uses() {
		s := msg.Step{Type: "step", V: msg.Version("step"), ID: u.ID, Kind: u.Kind, Name: u.Name,
			Guidance: []string{}, Tools: []string{}, Parameters: u.With, Templates: map[string]string{},
			Inputs: u.Inputs, Owns: u.Owns, DefHash: u.DefHash, Repeatable: u.Repeatable, RenamedFrom: u.RenamedFrom, Holds: u.Holds}
		if u.Kind == "gate" {
			s.State = "not ready"
			if st, ok := gates[u.ID]; ok {
				s.State = st
			}
		}
		s.Model = u.Model.Rows()
		for _, n := range u.Notes {
			if n.Text != "" {
				if s.Texts == nil {
					s.Texts = map[string]string{}
				}
				s.Texts[n.Name] = n.Text
			}
			if n.Kind == "tool" {
				s.Tools = append(s.Tools, n.Name)
			} else {
				s.Guidance = append(s.Guidance, n.Name)
			}
		}
		out = append(out, s)
	}
	return out
}

// renewPins is the command that writes SE's own pins.
const renewPins = "se test --update se/internal/process/guidance_test.go::TestInstalledPins"

// Pins gives the text of a pins file that pins every use with notes to the notes it gets now.
func (r *Resolution) Pins() []byte {
	var b strings.Builder
	b.WriteString("// The pins of the guidance (PS1.2 G6): each use's notes with the digest of their text.\n" +
		"// SE's own are written by `" + renewPins + "`.\npackage model\n\n" +
		"pins: {\n")
	for _, u := range r.Uses() {
		if len(u.Notes) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\t%s: {\n", strconv.Quote(u.ID))
		for _, n := range u.Notes {
			fmt.Fprintf(&b, "\t\t%s: %s\n", strconv.Quote(n.Name), strconv.Quote(n.Digest))
		}
		b.WriteString("\t}\n")
	}
	b.WriteString("}\n")
	return []byte(b.String())
}
