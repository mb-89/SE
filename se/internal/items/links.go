package items

// This file gives the findings that an item has beside others (IT1.5, PS2.3): a link that reaches no item, and the version of its
// template. The index keeps them of every item, and a push asks for those of its own files.

import (
	"errors"
	"path"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/std"
)

// LinkName gives the name a link target looks up: without its anchor or alias, and without / at the ends.
func LinkName(target string) string {
	name := target
	if i := strings.IndexAny(name, "#|"); i >= 0 {
		name = name[:i]
	}
	return strings.Trim(strings.TrimSpace(name), "/")
}

// Targets is what a link can reach: the files, and the paths by the ID and by the name of the file without .md.
type Targets struct {
	Is           func(p string) bool
	ByID, ByName map[string][]string
	Bare         func(name string) []string // the files that are no Markdown with this path, or else this file name; nil: there are none
}

// Bare gives Targets.Bare for the files at paths.
func Bare(paths []string) func(name string) []string {
	is := map[string][]string{} // by the name of the file, and by its path
	for _, p := range paths {
		if strings.HasSuffix(p, ".md") {
			continue
		}
		if name := path.Base(p); name != p {
			is[name] = append(is[name], p)
		}
	}
	for _, p := range paths { // the path as written comes first
		if !strings.HasSuffix(p, ".md") {
			is[p] = []string{p}
		}
	}
	return func(name string) []string { return is[name] }
}

// Resolve gives the path a link target reaches: the path as written, the path with .md, an id, then a file name
// that only one file has, as Obsidian does. An anchor (#) and an alias (|) are left out.
func (x Targets) Resolve(target string) string {
	name := LinkName(target)
	if name == "" {
		return ""
	}
	for _, p := range []string{name, name + ".md"} {
		if x.Is(p) {
			return p
		}
	}
	if ps := x.ByID[name]; len(ps) > 0 {
		return ps[0]
	}
	if ps := x.ByName[strings.TrimSuffix(name, ".md")]; len(ps) == 1 {
		return ps[0]
	}
	return ""
}

// ofATool says whether p is in a folder that a tool keeps for itself, such as .claude or .github. The tool reads the front
// matter there by its own rule.
func ofATool(p string) bool { return strings.HasPrefix(p, ".") && strings.Contains(p, "/") }

// Findings gives the findings of e that need no template: an unreadable front matter, and each link target that reaches no item
// (missing or ambiguous). A link can name any other file too, such as a picture. Two links to one target give one ID.
func (x Targets) Findings(e Entry) (out []msg.Finding) {
	p := e.Path
	if e.Problem != "" && !ofATool(p) {
		out = append(out, Unreadable(e))
	}
	for _, t := range e.Links {
		name := LinkName(t)
		if name == "" || x.Resolve(t) != "" {
			continue
		}
		files := x.ByName[strings.TrimSuffix(name, ".md")]
		if len(files) == 0 && x.Bare != nil { // a picture, or another file that is no item
			if files = x.Bare(name); len(files) == 1 {
				continue
			}
		}
		if len(files) > 1 {
			out = append(out, Finding(errid.ItemsLinkAmbiguous, p+"#"+t, p,
				"link [["+t+"]] names more than one item: "+strings.Join(files, ", "), "every link names exactly one item",
				"write the link with the folder, for example [["+strings.TrimSuffix(files[0], ".md")+"]]"))
		} else {
			out = append(out, Finding(errid.ItemsLinkMissing, p+"#"+t, p, "link [["+t+"]] names no item",
				"every link names an existing item", "fix the link or add "+name))
		}
	}
	return out
}

// VersionFindings gives the items whose template has another version now, and the kept versions that somebody edited
// (PS2.3).
func VersionFindings(docs *sedoc.Service, all []Entry) (out []msg.Finding) {
	asked := map[string]sedoc.Version{}
	for _, e := range all {
		ref, line := e.Template, e.Lines["template"]
		if head, ok := e.Fields["se"].(map[string]any); ok && ref == "" { // the head of a document (sedoc.ReadHome)
			ref, _ = head["template"].(string)
			line = e.Lines["se"]
		}
		if !strings.Contains(ref, "@") {
			continue
		}
		v, ok := asked[ref]
		if !ok {
			v = docs.Standing(ref)
			asked[ref] = v
			for _, dir := range v.Edited {
				out = append(out, Finding(errid.TemplatesFrozenEdited, dir, dir,
					"a file in "+dir+" is not as SE wrote it; the folder is not used",
					"the kept version of a template does not change", "restore "+dir+" from Git"))
			}
		}
		var f msg.Finding
		move := "set template: " + v.Now + " in " + e.Path + " to move it"
		switch v.State {
		case sedoc.VersionOld:
			f = Finding(errid.ItemsTemplateOld, e.Path, e.Path, e.Path+" is on "+ref+"; the template is now "+v.Now,
				"a person moves an item to the new version of its template", move)
			f.Severity = "warning"
		case sedoc.VersionMissing:
			f = Finding(errid.ItemsTemplateVersionMissing, e.Path, e.Path,
				e.Path+" is on "+ref+", which neither SE nor "+sedoc.FrozenDir+" has; the template is now "+v.Now,
				"SE has the version of the template that an item names", move)
		default:
			continue
		}
		f.Line = line
		out = append(out, f)
	}
	return out
}

// Wrong gives the findings of the items on the files changed, from the files themselves: what the index keeps can be of a
// tree before. tree holds the files, and all names each of them. Test data that is wrong on purpose has none.
func Wrong(tree sio.Files, all, changed []string) ([]msg.Finding, error) {
	pages := func(ps []string) []string {
		ps = slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return !strings.HasSuffix(p, ".md") })
		slices.Sort(ps)
		return slices.Compact(ps)
	}
	read := func(ps []string) (es []Entry, err error) {
		for _, p := range ps {
			b, err := tree.Read(p)
			if errors.Is(err, sio.ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
			es = append(es, Parse(p, b))
		}
		return es, nil
	}
	mine, err := read(slices.DeleteFunc(pages(changed), Planted))
	if err != nil {
		return nil, err
	}
	var out []msg.Finding
	if slices.ContainsFunc(mine, func(e Entry) bool { return len(e.Links) > 0 }) {
		every, err := read(pages(slices.Concat(all, changed))) // a link can name the ID of any of them
		if err != nil {
			return nil, err
		}
		there := map[string]bool{}
		x := Targets{Is: func(p string) bool { return there[p] }, ByID: map[string][]string{}, ByName: map[string][]string{}, Bare: Bare(all)}
		for _, e := range every {
			there[e.Path] = true
			name := strings.TrimSuffix(path.Base(e.Path), ".md")
			x.ByID[e.ID], x.ByName[name] = append(x.ByID[e.ID], e.Path), append(x.ByName[name], e.Path)
		}
		for _, e := range mine {
			out = append(out, x.Findings(e)...)
		}
	} else {
		for _, e := range mine {
			out = append(out, Targets{}.Findings(e)...)
		}
	}
	docs := &sedoc.Service{Std: std.FS, Files: tree}
	docs.Own()
	for _, f := range VersionFindings(docs, mine) {
		if slices.ContainsFunc(changed, func(p string) bool { return p == f.Path || strings.HasPrefix(p, f.Path+"/") }) {
			out = append(out, f)
		}
	}
	for _, e := range mine {
		if e.Template != "" && e.Problem == "" {
			t, err := docs.ItemTemplate(e.Template)
			out = append(out, Check(docs, e, t, err)...)
		}
	}
	return out, nil
}
