package state

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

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

// misplaced gives the files of items that stand in a folder below p, where nobody finds them.
func misplaced(f sio.Files, p, prefix string) (out []string, err error) {
	form := regexp.MustCompile(`(?i)^` + prefix + `[0-9]+\.md$`)
	var in func(dir string) error
	in = func(dir string) error {
		names, err := f.List(dir)
		if err != nil { // a file, or nothing
			return nil
		}
		for _, n := range names {
			at := dir + "/" + path.Base(n)
			if form.MatchString(path.Base(n)) && dir != strings.TrimSuffix(p, "/") {
				out = append(out, at)
			}
			if err := in(at); err != nil {
				return err
			}
		}
		return nil
	}
	err = in(strings.TrimSuffix(p, "/"))
	slices.Sort(out)
	return out, err
}

// below gives the text below the heading of a place "folder/#heading", of each file on its own and without code; "" for no such place.
func below(f sio.Files, place string) (string, error) {
	p, heading := PlaceOf(place)
	if p == "" {
		return "", nil
	}
	text, err := textOf(f, p)
	var out []string
	for _, one := range strings.Split(text, fileEnd) {
		if heading != "" {
			one, _ = section(one, heading)
		}
		fence := keep.Fence{}
		for _, l := range strings.Split(one, "\n") {
			if !fence.In(l) {
				out = append(out, l)
			}
		}
	}
	return strings.Join(out, "\n"), err
}

// putAway reads the backlog: the items there, each with why, and the lines that name an item in another form. An item is a line "W3: <why>", as a
// point of a list or not; the reason goes on to the next item.
func putAway(text, prefix string) (away map[string]string, odd []string) {
	away = map[string]string{}
	right := regexp.MustCompile(`^\s*(?:[-*+]\s+)?\**` + prefix + `0*([0-9]+)\**\s*:\**(.*)$`)
	begins := regexp.MustCompile(`(?i)^[\s>*+|_` + "`" + `-]*(?:[0-9]+[.)]\s*)?[\s*_|` + "`" + `]*` + prefix + `[0-9]+\b`)
	more := regexp.MustCompile(`(?i)\b` + prefix + `[0-9]+\**\s*:`)
	last := ""
	for _, l := range strings.Split(text, "\n") {
		m := right.FindStringSubmatch(l)
		switch {
		case m != nil && !more.MatchString(m[2]):
			last = prefix + m[1]
			away[last] += strings.TrimSpace(m[2])
		case m != nil, begins.MatchString(l), last == "" && names(l, prefix+anyNumber(l, prefix)):
			odd = append(odd, strings.TrimSpace(l))
		case last != "":
			away[last] = strings.TrimSpace(away[last] + " " + strings.TrimSpace(l))
		}
	}
	return away, odd
}

// anyNumber gives the first number of the prefix that the text names, "0" for none.
func anyNumber(text, prefix string) string {
	if m := regexp.MustCompile(`(?i)\b` + prefix + `0*([0-9]+)\b`).FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return "0"
}

// aWord says whether the text has a word with letters: more is for a reader to judge.
func aWord(text string) bool { return strings.IndexFunc(text, unicode.IsLetter) >= 0 }

// backlogForm says how a line of the backlog is.
func backlogForm(prefix string) string { return `a line of its own: "` + prefix + `3: <why>"` }

// planned gives what the output of h lacks of the ref n to items with files: each is named below the one heading, or put away below the other.
func planned(h msg.Hold, n msg.HoldRef, f sio.Files) (out []string, err error) {
	at, err := fileNames(f, n.From, n.Prefix)
	if err != nil {
		return nil, err
	}
	in, err := below(f, h.In+map[bool]string{true: "#" + n.Below}[n.Below != ""])
	if err != nil {
		return nil, err
	}
	away := map[string]string{}
	if n.Later != "" {
		text, err := below(f, h.In+"#"+n.Later)
		if err != nil {
			return nil, err
		}
		var odd []string
		away, odd = putAway(text, n.Prefix)
		for _, l := range odd {
			out = append(out, fmt.Sprintf(`%s cannot read %q below %q: write each one as %s`, h.In, l, n.Later, backlogForm(n.Prefix)))
		}
		for _, id := range inOrder(at, n.Prefix) {
			if why, ok := away[id]; ok && !aWord(why) {
				out = append(out, fmt.Sprintf(`%s has %s below %q with no word why: write %s`, h.In, id, n.Later, backlogForm(n.Prefix)))
			}
		}
	}
	var lack []string
	for _, id := range inOrder(at, n.Prefix) {
		if _, ok := away[id]; !ok && !names(in, id) {
			lack = append(lack, id)
		}
	}
	if len(lack) > 0 {
		t := fmt.Sprintf("%s does not name %s of %s", h.In, strings.Join(lack, ", "), n.From)
		if n.Below != "" {
			t += fmt.Sprintf(" below %q", n.Below)
		}
		if n.Later != "" {
			t += fmt.Sprintf(", and puts it into no backlog below %q", n.Later)
		}
		out = append(out, t)
	}
	return out, nil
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
	text, err := below(f, i.Later)
	if err != nil {
		return n, err
	}
	away, _ := putAway(text, i.Prefix)
	aside, err := below(f, i.Last)
	if err != nil {
		return n, err
	}
	order, err := below(f, i.Order)
	if err != nil {
		return n, err
	}
	n.all = inOrder(of, i.Prefix)
	at := func(id string) int { // where the plan names it first; one that it does not name comes last
		if k := nameOf(id).FindStringIndex(order); k != nil {
			return k[0]
		}
		return len(order)
	}
	slices.SortStableFunc(n.all, func(a, b string) int { return at(a) - at(b) })
	var open, set []string
	for _, id := range n.all {
		why, later := away[id]
		switch {
		case later && !aWord(why):
			n.noWhy = append(n.noWhy, id)
		case later:
			delete(n.files, id) // what stands there half written stops nobody
		case i.After != "" && after[id] == "":
			delete(n.files, id)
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
	} else {
		for _, id := range set {
			delete(n.files, id)
		}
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
	for _, dir := range slices.Compact([]string{h.In, cmp.Or(i.Of, h.In)}) {
		wrong, err := misplaced(f, dir, i.Prefix)
		if err != nil {
			return nil, err
		}
		for _, p := range wrong {
			out = append(out, fmt.Sprintf("%s is in a folder of its own, where SE does not count it: move it to %s", p, dir))
		}
	}
	if len(n.all) == 0 {
		in := h.In
		if i.Of != "" {
			in = i.Of
		}
		return append(out, fmt.Sprintf("%s has no file %s1.md: each item has a file of its own there, named by its number", in, i.Prefix)), nil
	}
	for _, id := range n.noWhy {
		p, heading := PlaceOf(i.Later)
		out = append(out, fmt.Sprintf(`%s has %s below %q with no word why: write %s`, p, id, heading, backlogForm(i.Prefix)))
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
	bare, err := bareOnes(h, f)
	if err != nil {
		return nil, err
	}
	for _, id := range inOrder(n.files, i.Prefix) {
		text, err := textOf(f, n.files[id])
		if err != nil {
			return nil, err
		}
		for _, p := range i.Parts {
			body, ok := section(text, p.Name)
			if !ok && p.Name == testCommandName { // a line of that name does as well
				body = line(text, p.Name)
				ok = body != ""
			} else if ok && p.Name != testCommandName && slices.ContainsFunc(i.Parts, func(o msg.Named) bool { return o.Name == testCommandName }) {
				body = besideLines(body, []msg.Named{{Name: testCommandName}}) // such a line belongs to no heading that it stands below
			}
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s has no heading %q: %s", n.files[id], p.Name, orNone(p)))
			case p.None && isNone(body), p.Bare && bare[id] && noneWhy(body):
			case p.Bare && noneWhy(body):
				out = append(out, fmt.Sprintf("%s says none below %q, and %s%s.md does not say none for its %s: %s", n.files[id], p.Name, cmp.Or(i.Of, h.In), id, strings.ToLower(strings.Join(i.Bare, " and its ")), p.Says))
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

// bareOnes gives the items with no code: those whose file in the folder of h.Files.Of says none below each heading of h.Files.Bare.
func bareOnes(h msg.Hold, f sio.Files) (map[string]bool, error) {
	i, out := h.Files, map[string]bool{}
	if len(i.Bare) == 0 {
		return out, nil
	}
	of, err := fileNames(f, cmp.Or(i.Of, h.In), i.Prefix)
	if err != nil {
		return nil, err
	}
	for id, name := range of {
		text, err := textOf(f, name)
		if err != nil {
			return nil, err
		}
		out[id] = !slices.ContainsFunc(i.Bare, func(heading string) bool { body, ok := section(text, heading); return !ok || !noneWhy(body) })
	}
	return out, nil
}

// noCodeYet says whether something stands in the output of h, and all of it is of items with no code.
func noCodeYet(h msg.Hold, f sio.Files) (bool, error) {
	n, err := nowOf(h, f)
	if err != nil || len(n.files) == 0 { // what stands there of one that is parked, or in the backlog, is not built
		return false, err
	}
	bare, err := bareOnes(h, f)
	for id := range n.files {
		if !bare[id] {
			return false, err
		}
	}
	return true, err
}

// itemRuns gives the test command of each item with code that is built, as its own file names it.
func itemRuns(h msg.Hold, f sio.Files) (runs []Run, err error) {
	n, err := nowOf(h, f)
	if err != nil {
		return nil, err
	}
	bare, err := bareOnes(h, f)
	if err != nil {
		return nil, err
	}
	for _, id := range inOrder(n.files, h.Files.Prefix) {
		if bare[id] {
			continue
		}
		text, err := textOf(f, n.files[id])
		if err != nil {
			return nil, err
		}
		v := line(text, testCommandName)
		if v == "" {
			body, _ := section(text, testCommandName)
			for _, l := range strings.Split(body, "\n") {
				if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "```") {
					v = l
					break
				}
			}
		}
		runs = append(runs, Run{Command: commandIn(v), File: n.files[id], Item: true})
	}
	return runs, nil
}

// NoCode gives, of a step that ends item by item and whose tests must pass, the place of its texts and the headings below which the file of an item with
// no code says none; every says that all items in that place are such ones. ok is false for any other step.
func NoCode(holds []msg.Hold, f sio.Files) (in string, headings []string, every, ok bool, err error) {
	i := slices.IndexFunc(holds, func(h msg.Hold) bool { return h.Files != nil && len(h.Files.Bare) > 0 })
	if i < 0 || !slices.ContainsFunc(holds, func(t msg.Hold) bool { return t.Tests == "pass" && t.Command == holds[i].In }) {
		return "", nil, false, false, nil
	}
	every, err = noCodeYet(holds[i], f)
	return holds[i].In, holds[i].Files.Bare, every, true, err
}

// Bare gives the items with no code among the files changed, and whether one with code is among them.
func Bare(holds []msg.Hold, f sio.Files, changed []string) (bare []string, code bool, err error) {
	for _, h := range holds {
		if h.Files == nil || len(h.Files.Bare) == 0 {
			continue
		}
		all, err := bareOnes(h, f)
		if err != nil {
			return nil, false, err
		}
		here, err := fileNames(f, h.In, h.Files.Prefix)
		if err != nil {
			return nil, false, err
		}
		for _, id := range inOrder(here, h.Files.Prefix) {
			switch {
			case !slices.Contains(changed, here[id]):
			case all[id]:
				bare = append(bare, id)
			default:
				code = true
			}
		}
	}
	return bare, code, nil
}

// putOff gives the items of b that are in the backlog with a word why, and whether that is all of them.
func putOff(b *msg.HoldBut, f sio.Files) (away []string, all bool, err error) {
	of, err := fileNames(f, b.Of, b.Prefix)
	if err != nil {
		return nil, false, err
	}
	text, err := below(f, b.Later)
	why, _ := putAway(text, b.Prefix)
	for _, id := range inOrder(of, b.Prefix) {
		if aWord(why[id]) {
			away = append(away, id)
		}
	}
	return away, len(away) > 0 && len(away) == len(of), err
}

// otherCommand gives the test command that stands in place of the one of the hold h; "" for none.
func otherCommand(h msg.Hold, away []string, f sio.Files) (string, error) {
	text, err := textOf(f, h.But.Command)
	left := line(text, h.But.Names)
	if !slices.ContainsFunc(away, func(id string) bool { return names(left, id) }) {
		return "", err
	}
	return commandIn(line(text, testCommandName)), err
}

// LeftOut gives the test command of a step that stands in place of the one of its hold, with the tests that it leaves out in the words of the output;
// all says that no test is run, for every item is in the backlog.
func LeftOut(holds []msg.Hold, f sio.Files) (command, left string, all bool, err error) {
	for _, h := range holds {
		if h.But == nil {
			continue
		}
		away, all, err := putOff(h.But, f)
		if err != nil || all {
			return "", "", all, err
		}
		if command, err = otherCommand(h, away, f); command == "" || err != nil {
			return "", "", false, err
		}
		text, err := textOf(f, h.But.Command)
		return command, line(text, h.But.Names), false, err
	}
	return "", "", false, nil
}

// NothingDue says whether the hold h of a step asks for nothing, as each item is in the backlog: its own items, or those whose test command it runs.
// It asks for no tests either while only items with no code are built.
func NothingDue(holds []msg.Hold, h msg.Hold, f sio.Files) (bool, error) {
	if h.Files == nil {
		i := slices.IndexFunc(holds, func(o msg.Hold) bool { return h.Tests != "" && o.Files != nil && o.In == h.Command })
		if i < 0 {
			return false, nil
		}
		h = holds[i]
		if none, err := noCodeYet(h, f); none || err != nil {
			return none, err
		}
	}
	n, err := nowOf(h, f)
	return n.parked && h.Files.Of != "", err
}

// aCommit is what can be the name of a commit.
var aCommit = regexp.MustCompile(`(?i)\b[0-9a-f]{4,40}\b`)

// Commits gives for each file of an item that has to name a commit the words there that can be one: the caller sees whether Git has any of them.
func Commits(holds []msg.Hold, f sio.Files) (map[string][]string, error) {
	out := map[string][]string{}
	for _, h := range holds {
		if h.Files == nil {
			continue
		}
		n, err := nowOf(h, f)
		if err != nil {
			return nil, err
		}
		for _, p := range h.Files.Parts {
			for _, name := range n.files {
				if !p.Commit {
					continue
				}
				text, err := textOf(f, name)
				if err != nil {
					return nil, err
				}
				body, _ := section(text, p.Name)
				for _, id := range aCommit.FindAllString(body, -1) {
					out[name] = append(out[name], strings.ToLower(id))
				}
			}
		}
	}
	return out, nil
}
