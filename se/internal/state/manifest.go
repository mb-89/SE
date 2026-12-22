package state

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
)

// manifestPath is the page that lists the documents of a project, each as an Obsidian link, which obs makes a chapter
// of, and as a plain link, which every viewer follows; in the order of the steps. A
// reader with no SE starts there: Obsidian, another agent, or a program that makes one page of the whole (Story 8).
const manifestPath = docsDir + "manifest.md"

const docsDir = "docs/"

// listed is a line of the manifest that lists a document.
var listed = regexp.MustCompile(`^\s*- \[\[([^\]|#]+)`)

// list writes the manifest anew at the end of the step, when the step has a document in docs/, and gives its path; "" when
// there is nothing to change. A line of the person stays; a document that is not listed comes at the end, those of the
// steps first; the line of a document that is gone goes. later are the changed files that this commit leaves out: the list
// names none of them yet.
func list(x sio.IO, model []Step, step Step, later []string) (string, error) {
	in := func(p string) bool { return strings.HasPrefix(p, docsDir) }
	if !slices.ContainsFunc(step.Owns, in) {
		return "", nil
	}
	names, err := x.Files.List(strings.TrimSuffix(docsDir, "/"))
	if err != nil {
		if errors.Is(err, sio.ErrNotFound) {
			return "", nil
		}
		return "", err
	}
	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(later, docsDir+n) })
	docs := map[string]string{} // the link of a document -> its title
	var order []string
	add := func(name, title string) {
		link, md := strings.CutSuffix(name, ".md")
		if _, have := docs[link]; md && !have && docsDir+name != manifestPath && slices.Contains(names, name) {
			docs[link], order = title, append(order, link)
		}
	}
	for _, s := range model {
		for _, p := range s.Owns {
			if in(p) {
				add(strings.TrimPrefix(p, docsDir), s.Name)
			}
		}
	}
	for _, n := range names {
		add(n, strings.TrimSuffix(n, ".md"))
	}
	old, err := x.Files.Read(manifestPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", err
	}
	if err != nil {
		old = []byte("---\ntitle: The documents of this project\n---\n\n")
	}
	var out []string
	for _, l := range strings.Split(strings.TrimRight(string(old), "\n"), "\n") {
		if m := listed.FindStringSubmatch(l); m != nil {
			if _, there := docs[m[1]]; !there && !strings.Contains(m[1], "/") {
				continue
			}
			order = slices.DeleteFunc(order, func(d string) bool { return d == m[1] })
			if l == fmt.Sprintf("- [[%s|%s]]", m[1], docs[m[1]]) { // the line as an older SE wrote it
				l = docLine(m[1], docs[m[1]])
			}
		}
		out = append(out, l)
	}
	if len(out) > 0 && out[len(out)-1] == "---" {
		out = append(out, "")
	}
	for _, d := range order {
		out = append(out, docLine(d, docs[d]))
	}
	text := strings.Join(out, "\n") + "\n"
	if text == string(old) {
		return "", nil
	}
	return manifestPath, x.Files.Write(manifestPath, []byte(text), owner)
}

// docLine is the line of the document doc in the manifest.
func docLine(doc, title string) string {
	file := doc + ".md"
	return fmt.Sprintf("- [[%s|%s]] ([%s](%s))", doc, title, file, strings.ReplaceAll(file, " ", "%20"))
}

// readme is the file where a reader of a project begins.
const readme = "README.md"

// lead refuses the end of the step that owns the README while a README does not name the list of documents: a reader begins
// there. The README is the person's file, so SE asks for the line and does not write it. A project with no README or no
// list has nothing to name. nil: nothing is missing.
func lead(x sio.IO, step Step) *cli.Answer {
	if !step.owned(readme) {
		return nil
	}
	b, err := x.Files.Read(readme)
	if err == nil {
		_, err = x.Files.Read(manifestPath)
	}
	if errors.Is(err, sio.ErrNotFound) || err == nil && strings.Contains(string(b), manifestPath) {
		return nil
	}
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the README ("+err.Error()+")", "run se "+step.ID+" again")
		return &a
	}
	a := cli.Refuse(errid.StateStepDocuments, "step "+step.ID+" is not done; nothing committed: "+readme+" does not name the list of the documents",
		"add this line to "+readme+": The documents: ["+manifestPath+"]("+manifestPath+"), then se "+step.ID)

	return &a
}
