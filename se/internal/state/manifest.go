package state

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	wstate "se/internal/work/state"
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

// sewn is the line of a document outside docs/ as SE writes it: with both links.
var sewn = regexp.MustCompile(`^- \[\[\.\./[^\]|]*\|[^\]]*\]\] \(\[[^\]]*\]\(\S*\)\)$`)

// documents gives the places of the step where its documents stand: a page, or a folder. The code of the project and its README are none.
func (s Step) documents() (out []string) {
	if len(s.Owns) > 3 { // the paths of the code
		return nil
	}
	for _, p := range s.Owns {
		p, _ = wstate.PlaceOf(p)
		if strings.HasSuffix(p, "/") && p != "src/" && p != "tests/" || strings.HasSuffix(p, ".md") && p != readme {
			out = append(out, p)
		}
	}
	return out
}

// pages gives the Markdown files at the place p, a file or a folder, in the order of their names.
func pages(f sio.Files, p string) ([]string, error) {
	if !strings.HasSuffix(p, "/") {
		if _, err := f.Read(p); err != nil {
			if errors.Is(err, sio.ErrNotFound) {
				return nil, nil
			}
			return nil, err
		}
		return []string{p}, nil
	}
	names, err := f.List(strings.TrimSuffix(p, "/"))
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var out []string
	for _, n := range names {
		full := p + n
		if wstate.InJunk(full) {
			continue
		}
		if strings.HasSuffix(n, ".md") {
			out = append(out, full)
			continue
		}
		if _, err := f.List(full); err != nil { // a file of another kind
			continue
		}
		more, err := pages(f, full+"/")
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// fromDocs gives the path p of the project as a link from docs/ has it.
func fromDocs(p string) string {
	if in, ok := strings.CutPrefix(p, docsDir); ok {
		return in
	}
	return "../" + p
}

// list writes the manifest anew at the end of the step, when the step has a document, and gives its path; "" when
// there is nothing to change. A line of the person stays; a document that is not listed comes at the end, those of the
// steps first; SE's line of a document that is gone goes. later are the changed files that this commit leaves out: the list
// names none of them yet.
func list(x sio.IO, model []Step, step Step, later []string) (string, error) {
	if len(step.documents()) == 0 {
		return "", nil
	}
	docs := map[string]string{} // the link of a document -> its title
	var order []string
	add := func(p, title string) {
		link, md := strings.CutSuffix(fromDocs(p), ".md")
		if _, have := docs[link]; md && !have && p != manifestPath && !slices.Contains(later, p) {
			docs[link], order = title, append(order, link)
		}
	}
	for _, s := range model {
		for _, place := range s.documents() {
			ps, err := pages(x.Files, place)
			if err != nil {
				return "", err
			}
			ps = slices.DeleteFunc(ps, func(p string) bool { return slices.Contains(later, p) })
			for _, p := range ps {
				title := s.Name
				if len(ps) > 1 {
					title += ": " + strings.TrimSuffix(path.Base(p), ".md")
				}
				add(p, title)
			}
		}
	}
	names, err := x.Files.List(strings.TrimSuffix(docsDir, "/"))
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", err
	}
	for _, n := range names {
		add(docsDir+n, strings.TrimSuffix(n, ".md"))
	}
	if len(order) == 0 {
		return "", nil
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
			if _, there := docs[m[1]]; !there && (!strings.Contains(m[1], "/") && bare.MatchString(l) || sewn.MatchString(l)) && !code {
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
	if len(order) > 0 && at > 0 {
		if l := out[at-1]; !strings.HasSuffix(l, "\n") {
			out[at-1] = l + eol
		}
		if strings.TrimSpace(out[at-1]) == "---" {
			if at == len(out) || !strings.HasSuffix(out[at], "\n") {
				out = slices.Insert(out, at, eol)
			}
			at++
		}
	}
	for _, d := range order {
		out = slices.Insert(out, at, docLine(d, docs[d])+eol)
		at++
	}
	text := strings.Join(out, "")
	if text == string(read) {
		return "", nil
	}
	return manifestPath, keep.Replace(x.Files, manifestPath, owner, read, []byte(text))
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
