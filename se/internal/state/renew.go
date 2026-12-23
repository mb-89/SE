package state

import (
	"encoding/json"
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/settings"
)

// A project is on the version of SE that its files fit (IN1.6, Q6): the line project.se of se.yaml names it. After another SE is
// installed, se new brings the files along, and writes the line last.

// VersionKey is the key of that line.
const VersionKey = "project.se"

// On gives the version of SE that the project is on; "" for a project from before the line.
func On(x sio.IO) string {
	v, _ := Read(x, Schema{VersionKey: ""}, "").Get(VersionKey)
	s, _ := v.Value.(string)
	return strings.TrimSpace(s)
}

// Behind says that the project is on another SE than the one that is here, and what to do; "" when it is on this one.
func Behind(x sio.IO) string {
	const do = "run se new, which brings its files to this one"
	switch on := On(x); {
	case on == releases.This():
		return ""
	case on == "":
		return "this project names no version of SE yet; SE here is " + releases.This() + ": " + do
	case newer(on, releases.This()):
		return "this project is on SE " + on + ", SE here is " + releases.This() + ": RUNME.cmd setup upgrade brings SE " + on +
			"; or, when the person went back to " + releases.This() + " on purpose, " + do
	default:
		return "this project is on SE " + on + ", SE here is " + releases.This() + ": " + do
	}
}

// newer says whether the version a comes after b.
func newer(a, b string) bool {
	return slices.Compare(numbers(a), numbers(b)) > 0
}

func numbers(v string) (out []int) {
	for _, m := range regexp.MustCompile(`\d+`).FindAllString(v, 3) {
		n := 0
		for _, d := range m {
			n = n*10 + int(d-'0')
		}
		out = append(out, n)
	}
	return out
}

// versionLine is the line of the version below project:, and projectLine the one of project: itself.
var (
	projectLine = regexp.MustCompile(`(?m)^project:[ \t]*(#.*)?\r?$`)
	versionLine = regexp.MustCompile(`^([ \t]+se:[ \t]+)([^\s#]+|"[^"]*"|'[^']*')(.*)$`)
)

// versioned gives se.yaml with the line project.se for this SE. It changes this one line, since other tools keep a section in
// the file; only a project: in another form than lines of its own is written anew by the settings.
func versioned(b []byte) ([]byte, error) {
	out := setLine(string(b))
	var is struct {
		Project map[string]any `yaml:"project"`
	}
	if yaml.Unmarshal([]byte(out), &is) == nil && is.Project["se"] == releases.This() {
		return []byte(out), nil
	}
	v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: releases.This()}
	b, err := settings.SetKey(b, "", VersionKey, v)
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return nil, errors.New("se.yaml does not read as YAML")
	}
	return b, nil
}

// setLine changes the line of the version, or adds it as the first one below project:.
func setLine(text string) string {
	at := projectLine.FindStringIndex(text)
	if at == nil {
		return text
	}
	lines := strings.Split(text[at[1]:], "\n") // the first one is the rest of project: itself
	indent, first := "", ""
	for i, l := range lines[1:] {
		t := strings.TrimSpace(l)
		if t == "" || t[0] == '#' {
			continue
		}
		own := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		if own == "" {
			break // the next top key
		}
		if first == "" {
			indent, first = own, l
		}
		if m := versionLine.FindStringSubmatch(l); m != nil && own == indent {
			lines[i+1] = m[1] + releases.This() + m[3]
			return text[:at[1]] + strings.Join(lines, "\n")
		}
	}
	if first == "" {
		return text
	}
	end := ""
	if strings.HasSuffix(first, "\r") {
		end = "\r"
	}
	return text[:at[1]] + "\n" + indent + "se: " + releases.This() + end + text[at[1]:]
}

// documents gives the Markdown files of the project whose front matter names a template: the ones that the documents' part looks
// at. A copy of a repository that Git keeps elsewhere, and what Git ignores, is not among them.
func documents(x sio.IO) ([]string, error) {
	var all []string
	_, err := x.VCS.Tip("HEAD")
	if err == nil {
		all, err = x.VCS.Files("HEAD")
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) { // with no commit yet, Untracked gives every file
		return nil, err
	}
	more, err := x.VCS.Untracked()
	if err != nil {
		return nil, err
	}
	var out []string
	all = append(all, more...)
	slices.Sort(all)
	for _, p := range slices.Compact(all) {
		if path.Ext(p) != ".md" {
			continue
		}
		b, err := x.Files.Read(p)
		if err != nil {
			continue // removed, and not committed yet
		}
		head, _, _ := strings.Cut(strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "---\n"), "\n---")
		if strings.HasPrefix(string(b), "---") && strings.Contains(head, "template:") && strings.Contains(head, "@") {
			out = append(out, p)
		}
	}
	return out, nil
}

// askDocs sends a request to the documents' part, the one writer of documents, and gives the lines of its answers.
func askDocs(x sio.IO, name string, args map[string]any) ([]string, error) {
	if x.Hub == nil {
		return nil, errors.New("SE's hub does not run")
	}
	p, err := x.Hub.Port(settings.ModuleName)
	if err != nil {
		return nil, err
	}
	by := "person"
	if x.Harness != nil {
		by = x.Harness.Caller(x.Env).Said()
	}
	ms, err := p.Call(name, &msg.Request{Kind: name, Actor: by, Args: args})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range ms {
		a, ok := m.(*msg.Answer)
		if !ok {
			return nil, errors.New("the documents' part gave no answer")
		}
		out = append(out, a.Lines...)
	}
	return out, nil
}

// move asks the documents' part which of the paths are on another template than SE has; with write
// it brings them to it.
func move(x sio.IO, paths []string, write bool) ([]sedoc.Move, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	lines, err := askDocs(x, sedoc.MoveName, map[string]any{"paths": paths, "write": write})
	if err != nil {
		return nil, err
	}
	var out []sedoc.Move
	for _, l := range lines {
		var d sedoc.Move
		if err := json.Unmarshal([]byte(l), &d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// said gives the line of a document for the person.
func said(m sedoc.Move) string {
	to := m.From + " is " + m.To + " now"
	if m.From == m.To {
		to = m.To + " changed"
	}
	switch m.Result {
	case sedoc.MoveDraft:
		return m.Path + ": " + to + "; it becomes a draft, for " + m.Why
	case sedoc.MoveStays:
		return m.Path + ": " + to + "; it stays as it is, for " + m.Why
	}
	return m.Path + ": " + to + m.Why
}
