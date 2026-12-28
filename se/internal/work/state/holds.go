package state

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	sio "se/internal/io"
	"se/internal/msg"
)

// This file checks what the output of a step says (#Hold, step.cue). SE can check that an output says something, that
// it has its parts and that it names the items it must answer. It cannot check that the words are true.

// Missing gives what the output of a step does not say yet, one sentence each; none when it says all of it. It reads
// the files as they are now and runs nothing: the tests of a hold are the checkpoint's (TestCommand).
func Missing(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		if h.Skip && answers(h) {
			if some, err := toAnswer(h, f); err != nil {
				return nil, err
			} else if !some {
				continue
			}
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		if len(words(text)) == 0 {
			out = append(out, h.In+" says nothing; it must have "+Asks(h))
			continue
		}
		if h.Skip && !answers(h) && says(line(text, "Skipped")) {
			continue
		}
		plain := len(h.Sections)+len(h.Lines)+len(h.Names) == 0 && h.Items == nil && !h.Verdict
		if (plain || h.Tests != "") && !says(text) {
			out = append(out, h.In+" says too little; it must have "+Asks(h))
		}
		seen := map[string]string{} // the text of a section -> its heading
		for _, s := range h.Sections {
			body, ok := section(text, s.Name)
			switch first, twice := seen[squeeze(body)]; {
			case !ok:
				out = append(out, fmt.Sprintf("%s has no heading %q: %s", h.In, s.Name, s.Says))
			case !says(body) || squeeze(body) == squeeze(s.Says):
				out = append(out, fmt.Sprintf("%s says nothing below %q: %s", h.In, s.Name, s.Says))
			case twice:
				out = append(out, fmt.Sprintf("%s says the same below %q as below %q: %s", h.In, s.Name, first, s.Says))
			default:
				seen[squeeze(body)] = s.Name
			}
		}
		for _, l := range h.Lines {
			if len(words(line(text, l.Name))) == 0 {
				out = append(out, fmt.Sprintf(`%s has no line "%s: ...": %s`, h.In, l.Name, l.Says))
			}
		}
		if h.Items != nil {
			out = append(out, itemFaults(holds, h, text)...)
		}
		if h.Verdict {
			v := words(line(text, "Verdict"))
			switch {
			case len(v) > 0 && v[0] == "failed":
				out = append(out, h.In+` has the verdict "failed": repair the chapter, then review it again`)
			case len(v) < 2 || v[0] != "passed":
				out = append(out, h.In+` has no line "Verdict: passed, by <who>" or "Verdict: failed, by <who>"`)
			}
		}
		for _, n := range h.Names {
			from, err := textOf(f, n.From)
			if err != nil {
				return nil, err
			}
			later, err := backlog(f, n.From, n.Prefix)
			if err != nil {
				return nil, err
			}
			var lack []string
			for _, id := range itemIDs(from, n.Prefix) {
				there := names(text, id)
				if h.Skip && answers(h) { // a result of its own: a word about it in another one is none
					there = slices.Contains(itemIDs(text, n.Prefix), id)
				}
				if !there && !later[id] {
					lack = append(lack, id)
				}
			}
			if len(lack) > 0 {
				out = append(out, fmt.Sprintf("%s does not name %s of %s: each %s there needs its answer here", h.In,
					strings.Join(lack, ", "), n.From, n.Prefix+"<number>"))
			}
		}
	}
	return out, nil
}

// answers says whether the items of a hold are the answers to items of the same names in another output, as a result is to a
// requirement.
func answers(h msg.Hold) bool {
	return h.Items != nil && slices.ContainsFunc(h.Names, func(n msg.HoldRef) bool { return n.Prefix == h.Items.Prefix })
}

// toAnswer says whether an output that the hold names has an item that is not in the backlog.
func toAnswer(h msg.Hold, f sio.Files) (bool, error) {
	for _, n := range h.Names {
		text, err := textOf(f, n.From)
		if err != nil {
			return false, err
		}
		later, err := backlog(f, n.From, n.Prefix)
		if err != nil {
			return false, err
		}
		if slices.ContainsFunc(itemIDs(text, n.Prefix), func(id string) bool { return !later[id] }) {
			return true, nil
		}
	}
	return false, nil
}

// beside gives the prefixes of the items that other holds ask for in the output of h: there an item of h ends too.
func beside(holds []msg.Hold, h msg.Hold) []string {
	var out []string
	for _, o := range holds {
		if o.In == h.In && o.Items != nil && o.Items.Prefix != h.Items.Prefix {
			out = append(out, o.Items.Prefix)
		}
	}
	return out
}

// aBacklogged begins the text of an item that is in the backlog, after the marks of its line.
var aBacklogged = regexp.MustCompile(`(?i)^[\s:.|*_\]-]*backlogged\s*:`)

// backlog gives the items of the prefix that are in the backlog, of the file p or of the files below the folder p: each
// item of a file that says state: backlogged, and each item whose text begins with "Backlogged:".
func backlog(f sio.Files, p, prefix string) (map[string]bool, error) {
	out := map[string]bool{}
	names, err := f.List(strings.TrimSuffix(p, "/"))
	if err != nil {
		text, err := textOf(f, p)
		if err != nil {
			return nil, err
		}
		whole := false
		if head, ok := strings.CutPrefix(text, "---\n"); ok {
			head, _, _ = strings.Cut(head, "\n---")
			whole = strings.TrimSpace(line(head, "state")) == "backlogged"
			if id := strings.TrimSpace(line(head, "id")); whole && id != "" {
				out[id] = true
			}
		}
		for _, id := range itemIDs(text, prefix) {
			if whole || aBacklogged.MatchString(item(text, prefix, id)) {
				out[id] = true
			}
		}
		return out, nil
	}
	for _, n := range names {
		if slices.Contains(Junk(), path.Base(n)) {
			continue
		}
		more, err := backlog(f, strings.TrimSuffix(p, "/")+"/"+path.Base(n), prefix)
		if err != nil {
			return nil, err
		}
		for id := range more {
			out[id] = true
		}
	}
	return out, nil
}

// Asks gives what a hold asks for, in words, for the person or the agent who writes the output.
func Asks(h msg.Hold) string {
	var parts []string
	for _, s := range h.Sections {
		parts = append(parts, fmt.Sprintf(`a heading %q: %s`, s.Name, s.Says))
	}
	if i := h.Items; i != nil {
		form := "- " + i.Prefix + "1: ..."
		if i.Results {
			form += " Result: pass."
		}
		for _, l := range i.Labels {
			form += " " + l.Name + ": ..."
		}
		t := fmt.Sprintf("items %q: %s", form, i.Says)
		for _, l := range i.Labels {
			t += "; " + l.Name + ": " + l.Says
		}
		if i.Results {
			t += `; "Result: open" for a check that only the person can do, on their own machine: Seen then says what you tried and what the person does`
		}
		parts = append(parts, t)
	}
	for _, l := range h.Lines {
		parts = append(parts, fmt.Sprintf(`a line "%s: ...": %s`, l.Name, l.Says))
	}
	if h.Verdict {
		parts = append(parts, `a line "Verdict: passed, by <who>" or "Verdict: failed, by <who>"`)
	}
	for _, n := range h.Names {
		parts = append(parts, "the name of each "+n.Prefix+"<number> of "+n.From)
	}
	if len(parts) == 0 {
		parts = append(parts, "its content")
	}
	if h.Skip && answers(h) {
		return "for each " + h.Items.Prefix + "<number> of " + h.Names[0].From + " that is not in the backlog: " + strings.Join(parts, "; ")
	}
	if h.Skip {
		return strings.Join(parts, "; ") + `; or a line "Skipped: ..." with the reason`
	}
	return strings.Join(parts, "; ")
}

// itemFaults gives the faults of the items a hold defines.
func itemFaults(holds []msg.Hold, h msg.Hold, text string) []string {
	i := h.Items
	ids := itemIDs(text, i.Prefix)
	if len(ids) == 0 {
		return []string{fmt.Sprintf(`%s has no item; write lines such as "- %s1: ...": %s`, h.In, i.Prefix, i.Says)}
	}
	var out []string
	if i.Results && onlyOpen(holds, h.In, text) {
		out = append(out, h.In+` has only open results: do the checks that you can do, and write "Result: pass" or "Result: fail"`)
	}
	for _, id := range ids {
		body := item(text, i.Prefix, id, beside(holds, h)...)
		lead := body
		for _, l := range i.Labels {
			if at := labelAt(lead, l.Name); at >= 0 {
				lead = lead[:at]
			}
			switch value := label(body, l.Name, i.Labels); {
			case labelAt(body, l.Name) < 0:
				out = append(out, fmt.Sprintf(`%s of %s has no "%s: ...": %s`, id, h.In, l.Name, l.Says))
			case l.Short && !tells(value), !l.Short && !says(value):
				out = append(out, fmt.Sprintf(`%s of %s: "%s:" says too little; write %s`, id, h.In, l.Name, l.Says))
			}
		}
		if i.Results {
			switch r := words(label(body, "Result", i.Labels)); {
			case len(r) > 0 && strings.HasPrefix(r[0], "fail"):
				out = append(out, id+" of "+h.In+" failed: repair the build and look again, or change what "+id+" asks for")
			case len(r) == 0 || !strings.HasPrefix(r[0], "pass") && r[0] != resultOpen:
				out = append(out, id+` of `+h.In+` has no "Result: pass", "Result: fail" or "Result: open"`)
			}
		} else if len(words(lead)) < min(2, 3-len(i.Labels)) && !says(lead) {
			out = append(out, fmt.Sprintf("%s of %s says nothing: %s", id, h.In, i.Says))
		}
	}
	return out
}

// resultOpen is the result of a check that only the person can do.
const resultOpen = "open"

// onlyOpen says whether each result in the output in waits for the person, those of every hold together.
func onlyOpen(holds []msg.Hold, in, text string) bool {
	all, open := 0, 0
	for _, h := range holds {
		if h.In == in && h.Items != nil && h.Items.Results {
			all += len(itemIDs(text, h.Items.Prefix))
			open += len(openIn(holds, h, text))
		}
	}
	return all > 0 && open == all
}

// openIn gives the items of a hold whose result is open.
func openIn(holds []msg.Hold, h msg.Hold, text string) []string {
	var out []string
	for _, id := range itemIDs(text, h.Items.Prefix) {
		if r := words(label(item(text, h.Items.Prefix, id, beside(holds, h)...), "Result", h.Items.Labels)); len(r) > 0 && r[0] == resultOpen {
			out = append(out, id)
		}
	}
	return out
}

// Open gives the items that wait for a check of the person: "R4 of docs/acceptance.md".
func Open(holds []msg.Hold, f sio.Files) []string {
	var out []string
	for _, h := range holds {
		if h.Items == nil || !h.Items.Results {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			continue
		}
		for _, id := range openIn(holds, h, text) {
			out = append(out, id+" of "+h.In)
		}
	}
	return out
}

// TestCommand gives what the project's tests must do at the end of the step ("fail" or "pass"), and the command that
// the hold's file names; "" for a step that runs no test.
func TestCommand(holds []msg.Hold, f sio.Files) (want, command string, err error) {
	for _, h := range holds {
		if h.Tests == "" {
			continue
		}
		text, err := textOf(f, h.Command)
		if err != nil {
			return "", "", err
		}
		return h.Tests, commandIn(line(text, "Test command")), nil
	}
	return "", "", nil
}

// commandIn gives the command of a line's value: what stands between the first two backquotes, else the whole value.
func commandIn(v string) string {
	if _, after, ok := strings.Cut(v, "`"); ok {
		if in, _, ok := strings.Cut(after, "`"); ok && strings.TrimSpace(in) != "" {
			return strings.TrimSpace(in)
		}
	}
	return strings.Trim(v, "`*. ")
}

// Junk are the names of the folders that a build or a test run makes. They are no output of a step.
func Junk() []string {
	return []string{"__pycache__", ".pytest_cache", "node_modules", ".venv", "target", "dist", "coverage"}
}

// textOf gives the text of the file p, or of every text file below the folder p ("docs/"), joined; "" when missing.
func textOf(f sio.Files, p string) (string, error) {
	b, err := f.Read(strings.TrimSuffix(p, "/"))
	if err == nil {
		if slices.Contains(b, 0) {
			return "", nil // no text
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n"), nil
	}
	names, lerr := f.List(strings.TrimSuffix(p, "/"))
	if lerr != nil {
		if errors.Is(lerr, sio.ErrNotFound) && errors.Is(err, sio.ErrNotFound) {
			return "", nil
		}
		return "", err
	}
	var out []string
	for _, n := range names {
		if slices.Contains(Junk(), path.Base(n)) {
			continue
		}
		t, err := textOf(f, strings.TrimSuffix(p, "/")+"/"+path.Base(n))
		if err != nil {
			return "", err
		}
		out = append(out, t)
	}
	return strings.Join(out, "\n"), nil
}

// fillers gives the words that stand where a text is still to come.
func fillers() []string {
	return []string{"todo", "tbd", "tba", "xxx", "fixme", "lorem", "ipsum", "placeholder", "none", "null", "nil",
		"undefined", "na", "asdf"}
}

// words gives the words of a text in lower case, without fillers and single letters.
func words(text string) []string {
	var out []string
	empty := fillers()
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) > 1 && !slices.Contains(empty, w) && strings.IndexFunc(w, unicode.IsLetter) >= 0 {
			out = append(out, w)
		}
	}
	return out
}

// idWord is the id of an item, such as r1: it says nothing by itself.
var idWord = regexp.MustCompile(`^[a-z]{1,2}[0-9]+$`)

// says says whether a text says something: three different words, or six different signs of a script that writes no
// blanks between words.
func says(text string) bool {
	seen, signs := map[string]bool{}, map[rune]bool{}
	for _, w := range words(text) {
		if !idWord.MatchString(w) {
			seen[w] = true
		}
	}
	for _, r := range text {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai) {
			signs[r] = true
		}
	}
	return len(seen) >= 3 || len(signs) >= 6
}

// tells says whether a short value is one: an id, a name or a number, no filler and no single letter.
func tells(value string) bool {
	return len(words(value)) > 0 || strings.IndexFunc(value, unicode.IsDigit) >= 0
}

func squeeze(s string) string { return strings.Join(words(s), " ") }

var heading = regexp.MustCompile(`^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)

// section gives the text below the heading name, up to the next heading of its level or above, without the headings
// in it. A heading that starts with the name counts ("Parts of the tool"), as does a numbered one ("2. Parts").
func section(text, name string) (string, bool) {
	level, fence := 0, false
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if m := heading.FindStringSubmatch(l); m != nil && !fence {
			switch {
			case level > 0 && len(m[1]) <= level:
				return strings.Join(out, "\n"), true
			case level == 0 && strings.HasPrefix(squeeze(m[2])+" ", squeeze(name)+" "):
				level = len(m[1])
			}
			continue
		}
		if level > 0 {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n"), level > 0
}

// line gives the value of the line "<name>: <value>"; list marks and bold around the name are allowed. A value on the
// next lines, as in a code block, counts too.
func line(text, name string) string {
	at := regexp.MustCompile(`(?im)^[\s>#*-]*` + regexp.QuoteMeta(name) + `\**\s*:\**[ \t]*(.*)$`).FindStringSubmatchIndex(text)
	if at == nil {
		return ""
	}
	if v := strings.TrimSpace(text[at[2]:at[3]]); v != "" {
		return v
	}
	for _, l := range strings.Split(text[at[1]:], "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "```") {
			return l
		}
	}
	return ""
}

// itemStart finds the lines that define an item of the prefix: "- R1: ...", "### R1 ...", "**R1** ...", "| R1 | ...".
func itemStart(prefix string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^[\s>#*|+-]*` + prefix + `([0-9]+)\b`)
}

// itemIDs gives the ids of the items that a text defines, in their order.
func itemIDs(text, prefix string) []string {
	var out []string
	for _, m := range itemStart(prefix).FindAllStringSubmatch(text, -1) {
		if n, _ := strconv.Atoi(m[1]); !slices.Contains(out, prefix+strconv.Itoa(n)) {
			out = append(out, prefix+strconv.Itoa(n))
		}
	}
	return out
}

// item gives the text of the item id: from its line to the next item, also one of the prefixes others, or to the next heading
// that is no item.
func item(text, prefix, id string, others ...string) string {
	starts := itemStart(prefix).FindAllStringSubmatchIndex(text, -1)
	for i, m := range starts {
		if n, _ := strconv.Atoi(text[m[2]:m[3]]); prefix+strconv.Itoa(n) != id {
			continue
		}
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		body := text[m[1]:end]
		for _, o := range others {
			if at := itemStart(o).FindStringIndex(body); at != nil {
				body = body[:at[0]]
			}
		}
		if h := regexp.MustCompile(`(?m)^#{1,6}\s`).FindStringIndex(body); h != nil {
			body = body[:h[0]]
		}
		return body
	}
	return ""
}

// labelAt gives the place of the label "<name>:" in a text, or -1.
func labelAt(text, name string) int {
	at := regexp.MustCompile(`(?i)(^|[^\pL])` + regexp.QuoteMeta(name) + `\**\s*:`).FindStringIndex(text)
	if at == nil {
		return -1
	}
	return at[0]
}

// label gives the text after the label "<name>:" up to the next label.
func label(text, name string, all []msg.Named) string {
	at := labelAt(text, name)
	if at < 0 {
		return ""
	}
	_, rest, _ := strings.Cut(text[at:], ":")
	end := len(rest)
	for _, l := range append([]msg.Named{{Name: "Result"}}, all...) {
		if i := labelAt(rest, l.Name); i >= 0 && l.Name != name {
			end = min(end, i)
		}
	}
	return rest[:end]
}

// Needs gives the places where a process keeps the requirements of its project, a file or a folder with "/": what its tests
// must name.
func Needs(holds []msg.Hold) []string {
	var out []string
	for _, h := range holds {
		if h.Tests == "" {
			continue
		}
		for _, n := range h.Names {
			if !slices.Contains(out, n.From) {
				out = append(out, n.From)
			}
		}
	}
	return out
}

// Traced says whether a document of the process traces the code file p with the text own: an output that must name items
// names the file, or its folder below a top one, or the file is such an output itself and names an item. doc is the
// document where a file can be named; "" when the process has none. read gives the text of a file, "" for none.
func Traced(holds []msg.Hold, p, own string, read func(p string) string) (doc string, ok bool) {
	dir := path.Dir(p) + "/"
	for _, h := range holds {
		for _, n := range h.Names {
			ids := itemIDs(read(n.From), n.Prefix)
			switch {
			case strings.HasSuffix(h.In, "/"):
				if strings.HasPrefix(p, h.In) && slices.ContainsFunc(ids, func(id string) bool { return names(own, id) }) {
					return doc, true
				}
			case len(h.Lines) > 0: // the document of the parts: it also names the test command
				text := read(h.In)
				if text != "" {
					doc = h.In
				}
				if strings.Contains(text, p) || strings.Count(dir, "/") > 1 && strings.Contains(text, dir) {
					return doc, true
				}
			}
		}
	}
	return doc, false
}

// Lack is an item with no example, and the line of the text where it starts.
type Lack struct {
	ID   string
	Line int
}

// concrete is what an example has and words about it have not: a number, a name in code or in quotes, a file.
var concrete = regexp.MustCompile("[0-9]|`[^`]+`|\"[^\"]+\"|“[^”]+”|\\b[\\w-]+\\.[a-z]{2,4}\\b")

// NoExample gives the items of a hold that lack the example their label owes. It sees whether an example stands there, not
// whether it is a good one.
func NoExample(h msg.Hold, text string) []Lack {
	if h.Items == nil {
		return nil
	}
	var out []Lack
	for _, l := range h.Items.Labels {
		if !l.Example {
			continue
		}
		for _, id := range itemIDs(text, h.Items.Prefix) {
			if concrete.MatchString(label(item(text, h.Items.Prefix, id), l.Name, h.Items.Labels)) {
				continue
			}
			line := 0
			for _, m := range itemStart(h.Items.Prefix).FindAllStringSubmatchIndex(text, -1) {
				if n, _ := strconv.Atoi(text[m[2]:m[3]]); line == 0 && h.Items.Prefix+strconv.Itoa(n) == id {
					line = 1 + strings.Count(text[:m[2]], "\n")
				}
			}
			out = append(out, Lack{id, line})
		}
	}
	return out
}

// names says whether a text names the item id, also inside a name of code: "test_r1_finds", "TestR1Finds".
func names(text, id string) bool {
	prefix := strings.TrimRight(id, "0123456789")
	n := strings.TrimPrefix(id, prefix)
	return regexp.MustCompile(`(?:(?:^|[^A-Za-z0-9])(?i:` + prefix + `)|[a-z]` + prefix + `)0*` + n + `(?:[^0-9]|$)`).MatchString(text)
}

// Count gives how many items of the prefix the file p defines.
func Count(f sio.Files, p, prefix string) int {
	text, _ := textOf(f, p) // a file that cannot be read defines none
	return len(itemIDs(text, prefix))
}

// Files gives how many files are below the folder p, without the folders that a build makes.
func Files(f sio.Files, p string) int {
	p = strings.TrimSuffix(p, "/")
	names, err := f.List(p)
	if err != nil {
		return 0
	}
	n := 0
	for _, name := range names {
		name = path.Base(name)
		if slices.Contains(Junk(), name) {
			continue
		}
		if _, err := f.Read(p + "/" + name); err == nil {
			n++
		} else {
			n += Files(f, p+"/"+name)
		}
	}
	return n
}
