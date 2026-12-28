package state

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
)

// This file reads the items that have a file each, such as the packages of work: W3.md in the folder of each output that they go through. Whether an
// item is there is the name of its file, never a word in a text. What a file says stands below its headings.

// fileNames gives the files of the items in the folder p, by the ID: W3 -> ch7/build/W3.md.
func fileNames(f sio.Files, p, prefix string) (map[string]string, error) {
	out := map[string]string{}
	names, err := f.List(strings.TrimSuffix(p, "/"))
	if errors.Is(err, sio.ErrNotFound) {
		return out, nil
	}
	form := regexp.MustCompile(`(?i)^` + prefix + `0*([0-9]+)\.md$`)
	for _, n := range names {
		if m := form.FindStringSubmatch(path.Base(n)); m != nil {
			out[prefix+m[1]] = strings.TrimSuffix(p, "/") + "/" + path.Base(n)
		}
	}
	return out, err
}

// inOrder gives the IDs by their numbers.
func inOrder(m map[string]string, prefix string) []string {
	var out []string
	for id := range m {
		out = append(out, id)
	}
	number := func(id string) int { n, _ := strconv.Atoi(strings.TrimPrefix(id, prefix)); return n }
	slices.SortFunc(out, func(a, b string) int { return number(a) - number(b) })
	return out
}

// below gives the text below the heading of a place "folder/#heading", without code; "" for no such place.
func below(f sio.Files, place string) (string, error) {
	p, heading := PlaceOf(place)
	if p == "" {
		return "", nil
	}
	text, err := textOf(f, p)
	if heading != "" {
		text, _ = section(text, heading)
	}
	fence := keep.Fence{}
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if !fence.In(l) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n"), err
}

// putAway gives the items in the backlog, each with why: a line "W3: <why>" below the heading of the place.
func putAway(f sio.Files, place, prefix string) (map[string]string, error) {
	text, err := below(f, place)
	out := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^[\s>*+|-]*`+prefix+`0*([0-9]+)\**\s*:(.*)$`).FindAllStringSubmatch(text, -1) {
		out[prefix+m[1]] = strings.Trim(m[2], " *|\t\r")
	}
	return out, err
}

// itemsNow is what a hold on items with files asks for now.
type itemsNow struct {
	all    []string          // the items that there are
	due    []string          // those whose file has to be here
	next   []string          // of these one has to be here
	files  map[string]string // the files that are here
	noWhy  []string          // those in the backlog with no word why
	parked bool              // each item is in the backlog: nothing is due
}

func nowOf(h msg.Hold, f sio.Files) (n itemsNow, err error) {
	i := h.Files
	in := func(p string) map[string]string {
		var m map[string]string
		if err == nil && p != "" {
			m, err = fileNames(f, p, i.Prefix)
		}
		return m
	}
	n.files = in(h.In)
	of := n.files
	if i.Of != "" {
		of = in(i.Of)
	}
	after, done := in(i.After), in(i.Done)
	if err != nil {
		return n, err
	}
	away, err := putAway(f, i.Later, i.Prefix)
	if err != nil {
		return n, err
	}
	aside, err := below(f, i.Last)
	if err != nil {
		return n, err
	}
	n.all = inOrder(of, i.Prefix)
	var open, set []string
	for _, id := range n.all {
		why, later := away[id]
		switch {
		case later && why == "":
			n.noWhy = append(n.noWhy, id)
		case later:
		case i.After != "" && after[id] == "":
			open = append(open, "") // it is under way before this output, so another one is no last one
		case done[id] != "":
			n.due = append(n.due, id)
		case i.Last != "" && names(aside, id):
			set = append(set, id)
		default:
			open = append(open, id)
		}
	}
	n.parked = len(n.all) > 0 && len(n.due)+len(open)+len(set)+len(n.noWhy) == 0
	if len(open) == 0 {
		n.due = append(n.due, set...)
	}
	open = slices.DeleteFunc(open, func(id string) bool { return id == "" })
	if i.One {
		n.next = open
	} else {
		n.due = append(n.due, open...)
	}
	return n, nil
}

// fileFaults gives what the files of the items lack.
func fileFaults(h msg.Hold, n itemsNow, f sio.Files) (out []string, err error) {
	i := h.Files
	if len(n.all) == 0 {
		in := h.In
		if i.Of != "" {
			in = i.Of
		}
		return []string{fmt.Sprintf("%s has no file %s1.md: each item has a file of its own there, named by its number", in, i.Prefix)}, nil
	}
	for _, id := range n.noWhy {
		p, heading := PlaceOf(i.Later)
		out = append(out, fmt.Sprintf(`%s has %s below %q with no word why: write "%s: " and why`, p, id, heading, id))
	}
	for _, id := range n.due {
		if n.files[id] == "" {
			out = append(out, fmt.Sprintf("%s has no file %s.md: %s", h.In, id, i.Says))
		}
	}
	if len(n.next) > 0 && !slices.ContainsFunc(n.next, func(id string) bool { return n.files[id] != "" }) {
		t := fmt.Sprintf("%s has no file for the next one, %s.md: %s", h.In, n.next[0], i.Says)
		if len(n.next) > 1 {
			t += "; also open: " + strings.Join(n.next[1:], ", ")
		}
		out = append(out, t)
	}
	for _, id := range inOrder(n.files, i.Prefix) {
		text, err := textOf(f, n.files[id])
		if err != nil {
			return nil, err
		}
		for _, p := range i.Parts {
			body, ok := section(text, p.Name)
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s has no heading %q: %s", n.files[id], p.Name, orNone(p)))
			case p.None && isNone(body):
			case p.Commit && len(aCommit.FindAllString(body, -1)) == 0:
				out = append(out, fmt.Sprintf("%s names no commit below %q: %s", n.files[id], p.Name, p.Says))
			case p.Short && !tells(body), !p.Short && !says(body), squeeze(body) == squeeze(p.Says):
				out = append(out, fmt.Sprintf("%s says too little below %q: %s", n.files[id], p.Name, orNone(p)))
			}
		}
	}
	return out, nil
}

// asksFiles says in words what a hold on items with files asks for.
func asksFiles(h msg.Hold) string {
	i := h.Files
	t := fmt.Sprintf("a file %s<number>.md for each item, such as %s1.md: %s", i.Prefix, i.Prefix, i.Says)
	if i.Of != "" {
		t = fmt.Sprintf("a file %s<number>.md for each one of %s: %s", i.Prefix, i.Of, i.Says)
	}
	if i.One {
		t += ". The next one is due while no other is under way, and others can stand here while earlier ones are built"
	}
	if i.After != "" {
		t += ". It is due when it has one in " + i.After
	}
	if i.Last != "" {
		p, heading := PlaceOf(i.Last)
		t += fmt.Sprintf(". One that %s names below %q waits, and the others go on", p, heading)
	}
	if i.Later != "" {
		p, heading := PlaceOf(i.Later)
		t += fmt.Sprintf(`. One that is not done now stands in %s below %q, as "%s3: <why>": only the person puts it there, so propose it to them`, p, heading, i.Prefix)
	}
	t += ". Each file has"
	for k, p := range i.Parts {
		t += map[bool]string{true: "", false: ";"}[k == 0] + fmt.Sprintf(" a heading %q: %s", p.Name, orNone(p))
	}
	return t
}

// OneByOne says whether the output of the step grows item by item: it is not done again, it goes on with the next.
func OneByOne(holds []msg.Hold) bool {
	return slices.ContainsFunc(holds, func(h msg.Hold) bool { return h.Files != nil && h.Files.Done != "" })
}

// NothingDue says whether the hold h of a step asks for nothing, as each item is in the backlog: its own items, or those whose test command it runs.
func NothingDue(holds []msg.Hold, h msg.Hold, f sio.Files) (bool, error) {
	if h.Files == nil {
		i := slices.IndexFunc(holds, func(o msg.Hold) bool { return h.Tests != "" && o.Files != nil && o.In == h.Command })
		if i < 0 {
			return false, nil
		}
		h = holds[i]
	}
	n, err := nowOf(h, f)
	return n.parked && h.Files.Of != "", err
}

// aCommit is what can be the name of a commit.
var aCommit = regexp.MustCompile(`\b[0-9a-f]{4,40}\b`)

// Commits gives for each file of an item that has to name a commit the words there that can be one: the caller sees whether Git has any of them.
func Commits(holds []msg.Hold, f sio.Files) (map[string][]string, error) {
	out := map[string][]string{}
	for _, h := range holds {
		if h.Files == nil {
			continue
		}
		at, err := fileNames(f, h.In, h.Files.Prefix)
		if err != nil {
			return nil, err
		}
		for _, p := range h.Files.Parts {
			for _, name := range at {
				if !p.Commit {
					continue
				}
				text, err := textOf(f, name)
				if err != nil {
					return nil, err
				}
				body, _ := section(text, p.Name)
				out[name] = append(out[name], aCommit.FindAllString(body, -1)...)
			}
		}
	}
	return out, nil
}
