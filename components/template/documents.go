package template

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// The documents' commands of `se templates` (commandline.go): renew records a document's newest
// inputs, stale names the documents an older template version made, documents checks every
// document of a folder against the template it derives from, and names each section its material
// left empty.

// Renew starts a new input phase of body, on reopen or an explicit opt-in, without inventing a
// field's answer: its recorded inputs and its marker of t go, and it is written again with t.
func Renew(t *Template, body string) (string, error) {
	body = inputsPattern.ReplaceAllString(body, "")
	var kept []string
	for _, line := range strings.Split(body, "\n") {
		if m := templateMarkerLine.FindStringSubmatch(line); m != nil && m[0] == line && m[1] == t.Name {
			continue
		}
		kept = append(kept, line)
	}
	doc := Parse(t, strings.Join(kept, "\n"), nil)
	if doc.err != nil {
		return "", doc.err
	}
	doc.inputs = t
	return Render(t, doc)
}

func (c *command) renew(templates Catalog, name string) (int, error) {
	if name == "" || !c.set("body-file") {
		return 0, c.fail("give the template to record and --body-file, the document to update in place")
	}
	t, err := c.template(templates, name)
	if err != nil {
		return 0, err
	}
	path := c.str("body-file")
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, c.fail("cannot read --path %s (%v)", path, err)
	}
	renewed, err := Renew(t, normalizeNewlines(string(data)))
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(path, []byte(renewed), 0o644); err != nil {
		return 0, c.fail("cannot write %s (%v)", path, err)
	}
	fmt.Fprintf(c.stdout, "Recorded new inputs: %s %s; complete its fields before the next check\n", t.Name, t.Version)
	return 0, nil
}

// fileDocument is one `*.md` under a folder, outside hidden folders: its path relative to the
// folder, its text, and the template and version its derived_from names ("" where it names none).
type fileDocument struct {
	where, text, template, version string
}

// visibleFiles calls visit with each file under folder, its path and its path relative to folder,
// leaving out every entry whose name starts with a dot and what cannot be read.
func visibleFiles(folder string, visit func(path, relative string, entry os.DirEntry)) {
	_ = filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		relative, _ := filepath.Rel(folder, path)
		if relative != "." && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.IsDir() {
			visit(path, relative, entry)
		}
		return nil
	})
}

func fileDocuments(folder string) []fileDocument {
	var found []fileDocument
	visibleFiles(folder, func(path, relative string, entry os.DirEntry) {
		if !strings.HasSuffix(entry.Name(), templateSuffix) {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil || !utf8.Valid(data) {
			return
		}
		text := normalizeNewlines(string(data))
		document := fileDocument{where: filepath.ToSlash(relative), text: text}
		if front := frontMatter.FindString(text); front != "" {
			if _, _, template, version, ok := derivedFrom(front); ok {
				document.template, document.version = template, version
			}
		}
		found = append(found, document)
	})
	sort.Slice(found, func(i, j int) bool { return found[i].where < found[j].where })
	return found
}

func (c *command) folder() (string, error) {
	path := c.str("path")
	if info, err := os.Stat(path); path == "" || err != nil || !info.IsDir() {
		return "", c.fail("--path %s is no folder; name the folder that holds the documents", path)
	}
	return path, nil
}

func (c *command) stale(templates Catalog) (int, error) {
	folder, err := c.folder()
	if err != nil {
		return 0, err
	}
	var older []string
	for _, document := range fileDocuments(folder) {
		if document.template == "" {
			continue
		}
		name := document.template[strings.LastIndex(document.template, "/")+1:]
		t, ok := templates[name]
		if !ok {
			fmt.Fprintf(c.stderr, "warning: %s: derived from %s %s, which is no template here\n", document.where, name, document.version)
			continue
		}
		parts, isVersion := versionParts(t, document.version)
		now, isNow := versionParts(t, t.Version)
		behind := document.version != t.Version
		if isVersion && isNow {
			behind = parts[0] < now[0] || parts[0] == now[0] && (parts[1] < now[1] || parts[1] == now[1] && parts[2] < now[2])
		}
		if behind {
			older = append(older, fmt.Sprintf("%s: derived from %s %s; the template is at %s", document.where, name, document.version, t.Version))
		}
	}
	if len(older) > 0 {
		fmt.Fprintln(c.stdout, strings.Join(older, "\n"))
	}
	return 0, nil
}

// RawInput is the raw input --input names: a file's text, or a folder's material, each text file
// under it outside hidden folders in path order, after a line `--- <path relative to the folder> ---`.
func RawInput(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("cannot read --input %s (%v)", path, err)
		}
		return normalizeNewlines(string(data)), nil
	}
	var parts []string
	var files []string
	visibleFiles(path, func(_, relative string, _ os.DirEntry) { files = append(files, relative) })
	sort.Strings(files)
	for _, relative := range files {
		data, err := os.ReadFile(filepath.Join(path, relative))
		if err != nil || !utf8.Valid(data) {
			continue
		}
		parts = append(parts, fmt.Sprintf("--- %s ---\n%s", filepath.ToSlash(relative), normalizeNewlines(string(data))))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("--input %s holds no text file; name the folder or the file the fields come from", path)
	}
	return strings.Join(parts, "\n"), nil
}

// Gaps are the sections of doc its material did not fill: each field with a section, its heading
// and why, `not in input` or `empty` (missing or empty), in the template's order.
func Gaps(t *Template, doc *Document) [][2]string {
	var found [][2]string
	for _, item := range t.Fields {
		if !item.InBody() {
			continue
		}
		value, present := doc.Fields.Get(item.Name)
		why := ""
		if notInInput(value) {
			why = "not in input"
		} else if e := emptiness(item, value, present); e == "missing" || e == "empty" {
			why = "empty"
		}
		if why != "" {
			heading := item.Heading
			if heading == "" {
				heading = item.Name
			}
			found = append(found, [2]string{heading, why})
		}
	}
	return found
}

func (c *command) documents(templates Catalog) (int, error) {
	folder, err := c.folder()
	if err != nil {
		return 0, err
	}
	var raw *string
	if c.set("input") {
		text, err := RawInput(c.str("input"))
		if err != nil {
			return 0, c.fail("%v", err)
		}
		raw = &text
	}
	var lines, holes []string
	count, refused := 0, false
	for _, document := range fileDocuments(folder) {
		if document.template == "" {
			continue
		}
		count++
		name := document.template[strings.LastIndex(document.template, "/")+1:]
		t, ok := templates[name]
		if !ok {
			lines = append(lines, fmt.Sprintf("%s: refuse: derived_from [template]: %s is no template here; put it in the project's %s/ or name the template the document derives from", document.where, name, TemplatesFolder))
			refused = true
			continue
		}
		doc := Parse(t, document.text, nil)
		found := Check(t, doc, raw)
		refused = refused || Refused(found)
		for _, line := range capped(found) {
			lines = append(lines, document.where+": "+line)
		}
		for _, gap := range Gaps(t, doc) {
			holes = append(holes, fmt.Sprintf("%s: %s: %s", document.where, gap[0], gap[1]))
		}
	}
	if count == 0 {
		lines = append(lines, folder+": no document here derives from a template; fill one with `se templates fill`, which records its derived_from")
		refused = true
	}
	summary := fmt.Sprintf("%d document%s: ", count, plural(count))
	if refused {
		summary += "refused; fix every finding and fill again"
	} else {
		summary += "pass"
	}
	if len(holes) > 0 {
		summary += fmt.Sprintf("; %d section%s the material did not fill, named above: tell the person each", len(holes), plural(len(holes)))
	}
	fmt.Fprintln(c.stdout, strings.Join(append(append(lines, holes...), summary), "\n"))
	if refused {
		return 1, nil
	}
	return 0, nil
}
