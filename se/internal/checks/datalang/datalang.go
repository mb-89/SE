// Package datalang checks that SE has one data language (PS2.5, C10): a file that people or agents edit as data is
// YAML, alone or as the front matter of a Markdown file. A list names the files that may be in another language, each
// group with its reason.
package datalang

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/msg"
)

// The rules of the check. Their help entries are in se/internal/checks/module.yaml.
const (
	OtherRule = "datalang.other" // a data file in another language that no row covers
	StaleRule = "datalang.stale" // a row that covers no file
)

// The kinds of a row: why the files may be in another language.
const (
	Protocol  = "protocol"  // a protocol requires the format: the reason names it
	Tool      = "tool"      // a chosen tool requires it: the reason names the decision that chose the tool
	Generated = "generated" // a program writes the file, and nobody edits it: the reason names the program
)

// Row covers the files of one pattern: * stands for a part of one name, ** for any folders.
type Row struct {
	Path   string `yaml:"path"`
	Kind   string `yaml:"kind"`
	Reason string `yaml:"reason"`
}

// List is one list of files that may be in another language. Name is its file.
type List struct {
	Name string
	Rows []Row
}

const format = "datalang/1"

//go:embed list.yaml
var own string

// SE gives the list of SE's own repository.
func SE() List {
	l, err := Load("se/internal/checks/datalang/list.yaml", []byte(own))
	if err != nil {
		panic(err) // the list is a part of the program
	}
	return l
}

// decision finds the ID of a decision, such as DEC-9f.
var decision = regexp.MustCompile(`\bDEC-?[0-9A-Z][0-9A-Za-z]*\b`)

// Load reads the list in b; name is its file. A row says its path, its kind and its reason.
func Load(name string, b []byte) (List, error) {
	var doc struct {
		Format string `yaml:"format"`
		Rows   []Row  `yaml:"rows"`
	}
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&doc); err != nil {
		return List{}, fmt.Errorf("%s: %w", name, err)
	}
	if doc.Format != format {
		return List{}, fmt.Errorf("%s: the format is %q; want %s", name, doc.Format, format)
	}
	for i, r := range doc.Rows {
		bad := func(why string) (List, error) {
			return List{}, fmt.Errorf("%s: row %d (%s): %s", name, i+1, r.Path, why)
		}
		_, err := path.Match(r.Path, "")
		switch {
		case r.Path == "" || r.Reason == "":
			return bad("it needs a path, a kind and a reason")
		case err != nil:
			return bad(err.Error())
		case !slices.Contains([]string{Protocol, Tool, Generated}, r.Kind):
			return bad(fmt.Sprintf("the kind is %q; want %s, %s or %s", r.Kind, Protocol, Tool, Generated))
		case r.Kind == Tool && !decision.MatchString(r.Reason):
			return bad("the reason of a tool names the decision that chose it, such as DEC-9f")
		}
	}
	return List{Name: name, Rows: doc.Rows}, nil
}

// Match says whether the pattern of a row covers the file p.
func Match(pattern, p string) bool {
	var match func(ps, ns []string) bool
	match = func(ps, ns []string) bool {
		if len(ps) == 0 || len(ns) == 0 {
			return len(ps) == 0 && len(ns) == 0
		}
		if ps[0] == "**" {
			return len(ps) == 1 || match(ps[1:], ns) || match(ps, ns[1:])
		}
		ok, _ := path.Match(ps[0], ns[0])
		return ok && match(ps[1:], ns[1:])
	}
	return match(strings.Split(pattern, "/"), strings.Split(p, "/"))
}

// languages gives the other data languages by the extension of their files, with no dot. CUE is SE's schema language (DEC-8a).
func languages() map[string]string {
	return map[string]string{"toml": "TOML", "json": "JSON", "jsonl": "JSON", "ndjson": "JSON", "json5": "JSON", "jsonc": "JSON",
		"ini": "INI", "cfg": "INI", "conf": "INI", "properties": "INI", "xml": "XML", "plist": "XML", "csv": "CSV", "tsv": "CSV", "hcl": "HCL"}
}

// Check gives a finding for each of the files paths of fsys that holds data in another language than YAML and that no
// row of the lists covers, and for each row that covers none of them.
func Check(fsys fs.FS, paths []string, lists ...List) ([]msg.Finding, error) {
	var out []msg.Finding
	used := map[*Row]bool{}
	for _, p := range paths {
		lang, line, err := language(fsys, p)
		if err != nil {
			return nil, err
		}
		if lang == "" {
			continue
		}
		covered := false
		for _, l := range lists {
			for i := range l.Rows {
				if r := &l.Rows[i]; Match(r.Path, p) {
					used[r], covered = true, true
				}
			}
		}
		if !covered {
			out = append(out, finding(OtherRule, p, "", line, p+" holds data as "+lang,
				"data that people or agents edit is YAML, alone or as Markdown front matter (C10)",
				"write it as YAML, or add a row with its reason to the list of the check"))
		}
	}
	for _, l := range lists {
		for i := range l.Rows {
			if r := &l.Rows[i]; !used[r] {
				out = append(out, finding(StaleRule, l.Name, strings.ReplaceAll(r.Path, " ", "-"), 0, "the row "+r.Path+" of "+l.Name+" covers no file",
					"each row covers a file, so the list only shrinks", "take the row "+r.Path+" off "+l.Name))
			}
		}
	}
	return out, nil
}

// language gives the other data language of the file p, "" for none, and the line of its front matter.
func language(fsys fs.FS, p string) (lang string, line int, err error) {
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(p)), ".")
	if ext != "md" {
		return languages()[ext], 0, nil
	}
	f, err := fsys.Open(p)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	head := make([]byte, 4)
	n, err := io.ReadFull(f, head)
	if err != nil && n < 4 && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", 0, err
	}
	if s := string(head[:n]); s == "+++\n" || s == "+++\r" {
		return "TOML", 1, nil
	}
	return "", 0, nil
}

// finding gives one error finding of the check.
func finding(rule, p, part string, line int, cause, expectation, remedy string) msg.Finding {
	id := rule + "@" + p
	if part != "" {
		id += "#" + part
	}
	return msg.Finding{Type: "finding", V: 1, ID: id, Rule: rule, Severity: "error", Path: p, Line: line,
		Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}
