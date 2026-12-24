// Package derived keeps each item at one home (PS2.4, F44.c): the mark in a view that SE derives from an item, and the commit that
// takes no file with it.
//
// serves: F44.c
package derived

// This file keeps each item at one home (PS2.4, F44.c). SE writes a mark into each view that it derives from an item,
// and a commit takes no file with that mark. Only the mark counts, never the name of the file.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io/port"
)

// The marks: a meta element of a page, a key of the front matter of a text, a top-level key of a JSON object.
const (
	textMark = "se-derived"
	jsonMark = "x-se-derived"
)

// markIn is how much of a file is searched for its mark.
const markIn = 4 << 10

// metaMark finds the mark of a page. The mark of a static snapshot (data.Marker) counts too: a snapshot is a view.
var (
	metaMark = regexp.MustCompile(`(?i)<meta\s+name="se-(?:derived|snapshot)"\s+content="([^"]*)"`)
	headTag  = regexp.MustCompile(`(?i)<head[^>]*>`)
)

// Viewable says whether a file at p can have a mark: by its extension.
func Viewable(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".html", ".htm", ".json", ".md", ".yaml", ".yml":
		return true
	}
	return false
}

// Stamp gives the content of the file p with the mark: SE derived it from source, by the template version (<name>@<version>).
func Stamp(p, source, version string, content []byte) []byte {
	insert := func(at int, text string) []byte {
		return append(append(append([]byte{}, content[:at]...), text...), content[at:]...)
	}
	value := source + "@" + version
	switch ext := strings.ToLower(path.Ext(p)); ext {
	case ".html", ".htm":
		at := 0
		if i := headTag.FindIndex(content); i != nil {
			at = i[1]
		}
		return insert(at, `<meta name="`+textMark+`" content="from=`+html.EscapeString(source+"; template="+version)+`">`)
	case ".json":
		i := bytes.IndexByte(content, '{')
		if i < 0 {
			return content
		}
		k, _ := json.Marshal(value)
		mark := `"` + jsonMark + `": ` + string(k)
		if !bytes.HasPrefix(bytes.TrimSpace(content[i+1:]), []byte("}")) {
			mark += ","
		}
		return insert(i+1, mark)
	case ".md", ".yaml", ".yml":
		line, _ := yaml.Marshal(map[string]string{textMark: value})
		if first, _, ok := bytes.Cut(content, []byte("\n")); ok && string(bytes.TrimRight(first, "\r")) == "---" {
			return insert(len(first)+1, string(line))
		}
		if ext == ".md" {
			return insert(0, "---\n"+string(line)+"---\n\n")
		}
		return insert(0, string(line))
	}
	return content
}

// From says whether the content of the file p has the mark, and from what SE derived it.
func From(p string, content []byte) (from string, ok bool) {
	content = content[:min(len(content), markIn)]
	switch ext := strings.ToLower(path.Ext(p)); ext {
	case ".html", ".htm":
		m := metaMark.FindSubmatch(content)
		if m == nil {
			return "", false
		}
		from = html.UnescapeString(string(m[1])) // from=<source>; template=<version>, or page=<page>; rule=...
		from, _, _ = strings.Cut(from, "; template=")
		from, _, _ = strings.Cut(from, "; rule=")
		_, from, _ = strings.Cut(from, "=")
		return from, true
	case ".json":
		return jsonFrom(content)
	case ".md", ".yaml", ".yml":
		for i, l := range strings.Split(string(content), "\n") {
			l = strings.TrimRight(l, "\r")
			switch {
			case i == 0 && l == "---":
			case ext == ".md" && (i == 0 || l == "---"): // no front matter, or its end
				return "", false
			case strings.HasPrefix(l, textMark+":"):
				var v map[string]string
				if yaml.Unmarshal([]byte(l), &v) != nil {
					return "", false
				}
				return sourceOf(v[textMark]), true
			}
		}
	}
	return "", false
}

// jsonFrom reads the top-level keys of the JSON object that starts in b, up to the mark.
func jsonFrom(b []byte) (from string, ok bool) {
	d := json.NewDecoder(bytes.NewReader(b))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return "", false
	}
	for d.More() {
		k, err := d.Token()
		if err != nil {
			return "", false
		}
		var v any
		if d.Decode(&v) != nil {
			return "", false
		}
		if s, text := v.(string); k == jsonMark && text {
			return sourceOf(s), true
		}
	}
	return "", false
}

// sourceOf gives the source of a mark <source>@<name>@<version>.
func sourceOf(v string) string {
	for range 2 {
		if i := strings.LastIndexByte(v, '@'); i >= 0 {
			v = v[:i]
		}
	}
	return v
}

// Home gives the cause and the remedy of a commit that takes the files paths, "" when it takes no view: a file with the mark
// is a second home of its source. A file that is gone passes.
func Home(files sio.Files, paths []string) (cause, remedy string) {
	var found, named []string
	for _, p := range paths {
		if !Viewable(p) {
			continue
		}
		b, err := files.Read(p)
		if err != nil {
			continue
		}
		if from, ok := From(p, b); ok {
			shown := p
			if strings.Contains(p, " ") {
				shown = `"` + p + `"` // the remedy is a command
			}
			found = append(found, shown)
			named = append(named, p+" (from "+from+")")
		}
	}
	if len(found) == 0 {
		return "", ""
	}
	n, more := "1 derived file", ""
	if len(found) > 1 {
		n = fmt.Sprintf("%d derived files", len(found))
	}
	if len(found) > 3 {
		more, named, found = fmt.Sprintf(", and %d more", len(found)-3), named[:3], found[:3]
	}
	return n + " in the commit: " + strings.Join(named, ", ") + more,
		"remove the derived file from the commit (delete it, or git rm --cached " + strings.Join(found, " ") + "); SE derives it again when needed"
}
