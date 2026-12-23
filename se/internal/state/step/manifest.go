package step

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/state"
)

// manifestPath is the page that lists the documents of a project, each as an Obsidian link, which obs makes a chapter
// of, and as a plain link, which every viewer follows; in the order of the steps. A
// reader with no SE starts there: Obsidian, another agent, or a program that makes one page of the whole (Story 8).
const manifestPath = docsDir + "manifest.md"

const docsDir = "docs/"

// listed is a line of the manifest that lists a document.
var listed = regexp.MustCompile(`^\s*- \[\[([^\]|#]+)`)

// bare is a line as SE writes it, now or before, with the title behind the bar: it holds no word of the person.
var bare = regexp.MustCompile(`^- \[\[[^\]|]*\|[^\]]*\]\]( \(\[[^\]]*\]\(\S*\)\))?$`)

// list writes the manifest anew at the end of the step, when the step has a document in docs/, and gives its path; "" when
// there is nothing to change. A line of the person stays; a document that is not listed comes at the end, those of the
// steps first; SE's line of a document that is gone goes. later are the changed files that this commit leaves out: the list
// names none of them yet.
func list(x sio.IO, model []state.Step, step state.Step, later []string) (string, error) {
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
	known := func(name, title string) {
		link, md := strings.CutSuffix(name, ".md")
		if _, have := docs[link]; md && !have && docsDir+name != manifestPath && slices.Contains(names, name) {
			docs[link], order = title, append(order, link)
		}
	}
	for _, s := range model {
		for _, p := range s.Owns {
			if in(p) {
				known(strings.TrimPrefix(p, docsDir), s.Name)
			}
		}
	}
	for _, n := range names {
		known(n, strings.TrimSuffix(n, ".md"))
	}
	old, err := x.Files.Read(manifestPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", err
	}
	read := old
	if err != nil {
		old = []byte("---\ntitle: The documents of this project\n---\n\n")
	}
	eol := keep.EOL(string(old))
	var out []string
	var fence keep.Fence // a line in a block of code stays as it is; its document counts as listed all the same
	for _, line := range strings.SplitAfter(string(old), "\n") {
		l := strings.TrimRight(line, "\r\n")
		code := fence.In(l)
		if m := listed.FindStringSubmatch(l); m != nil {
			if _, there := docs[m[1]]; !there && !strings.Contains(m[1], "/") && bare.MatchString(l) && !code {
				continue
			}
			order = slices.DeleteFunc(order, func(d string) bool { return d == m[1] })
			if !code && l == fmt.Sprintf("- [[%s|%s]]", m[1], docs[m[1]]) { // the line as an older SE wrote it
				line = docLine(m[1], docs[m[1]]) + line[len(l):]
			}
		}
		out = append(out, line)
	}
	at := len(out) // the new lines come behind the last line that is not empty
	for at > 0 && strings.TrimSpace(out[at-1]) == "" {
		at--
	}
	var add []string
	for _, d := range order {
		add = append(add, docLine(d, docs[d])+eol)
	}
	if len(add) > 0 && at > 0 {
		out[at-1] = strings.TrimRight(out[at-1], "\r\n") + eol
		if strings.TrimSpace(out[at-1]) == "---" { // an empty line stands behind the front matter
			if add = slices.Insert(add, 0, eol); at < len(out) && strings.HasSuffix(out[at], "\n") {
				out = slices.Delete(out, at, at+1)
			}
		}
	}
	out = slices.Insert(out, at, add...)
	text := strings.Join(out, "")
	if text == string(read) {
		return "", nil
	}
	return manifestPath, keep.Replace(x.Files, manifestPath, state.Element, read, []byte(text))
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
func lead(x sio.IO, step state.Step) *cli.Answer {
	if !step.Owned(readme) {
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
