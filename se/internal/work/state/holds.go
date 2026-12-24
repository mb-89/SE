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

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/work/state/kept"
)

// This file checks what the output of a step says (#Hold, step.cue). SE can check that an output says something, that
// it has its parts and that it names the items it must answer. It cannot check that the words are true.

// Missing gives what the output of a step does not say yet, one sentence each; none when it says all of it. It reads
// the files as they are now and runs nothing: the tests of a hold are the checkpoint's (TestCommand).
func Missing(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		text, err := Text(f, h.In)
		if err != nil {
			return nil, err
		}
		if h.Skip && says(line(text, "Skipped")) {
			continue
		}
		docs, _, err := Documents(f, h.In)
		if err != nil {
			return nil, err
		}
		draft, formed := false, false
		for _, d := range docs {
			if d.Draft && strings.HasPrefix(d.Template, FormPrefix) {
				draft = true
				out = append(out, d.Path+" is a draft: answer its open questions")
			}
			formed = formed || !d.Draft && (d.Template == matrix || strings.HasPrefix(d.Template, FormPrefix))
		}
		if draft {
			continue
		}
		if len(words(text)) == 0 {
			out = append(out, h.In+" says nothing; it must have "+Asks(h))
			continue
		}
		plain := len(h.Sections)+len(h.Lines)+len(h.Names) == 0 && h.Items == nil && !h.Verdict
		if formed { // the gate of the documents judged what each field says
			h.Sections, h.Items = nil, nil
		}
		if (plain || h.Tests != "") && !says(text) {
			out = append(out, h.In+" says too little; it must have "+Asks(h))
		}
		seen := map[string]string{} // the text of a section -> its heading
		for _, s := range h.Sections {
			body, ok := section(text, s.Name)
			switch first, twice := seen[squeeze(body)]; {
			case !ok:
				out = append(out, fmt.Sprintf("%s has no heading %q: %s", h.In, s.Name, s.Says))
			case len(words(body)) > 0 && !says(body):
				out = append(out, fmt.Sprintf("%s says too little below %q, three words at least: %s", h.In, s.Name, s.Says))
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
			out = append(out, itemFaults(h, text)...)
		}
		if h.Verdict {
			out = append(out, verdictFaults(h, text)...)
		}
		for _, n := range h.Names {
			from, err := Text(f, n.From)
			if err != nil {
				return nil, err
			}
			var lack []string
			for _, id := range itemIDs(from, n.Prefix) {
				if !names(text, id) {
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

// The documents that stand for the headings and items of a hold (TPL1): each form of se-std, and the Pugh matrix. A draft of
// a matrix can be older than the forms, beside a text that says all: it holds up no step.
const (
	FormPrefix = "se-std/form/"
	matrix     = "se-std/pugh"
)

// Document is a document that SE keeps, in the output of a step.
type Document struct {
	Path     string
	Template string // without its version: se-std/form/modules
	Draft    bool   // not complete yet
}

// Documents gives the documents at p, a file or a folder, and says whether a text of any other kind stands there too.
func Documents(f sio.Files, p string) (docs []Document, other bool, err error) {
	err = eachText(f, p, func(p, text string) {
		f, ok := kept.Front(text)
		if !ok {
			other = other || strings.TrimSpace(text) != ""
			return
		}
		var head struct {
			SE struct{ Template, State string }
		}
		_ = yaml.Unmarshal([]byte(f.Head), &head) // a broken head names no template
		name, _, _ := strings.Cut(head.SE.Template, "@")
		docs = append(docs, Document{Path: p, Template: name, Draft: head.SE.State != "complete"})
	})
	return docs, other, err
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
		parts = append(parts, fmt.Sprintf("a heading %q: %s", msg.PointsHeading, pointsSay), "a line "+verdictLines)
	}
	for _, n := range h.Names {
		parts = append(parts, "the name of each "+n.Prefix+"<number> of "+n.From)
	}
	if len(parts) == 0 {
		parts = append(parts, "its content")
	}
	if h.Skip {
		return strings.Join(parts, "; ") + `; or a line "Skipped: ..." with the reason`
	}
	return strings.Join(parts, "; ")
}

// ItemText is an item that an output defines, with its text.
type ItemText struct{ ID, Text string }

// ItemTexts gives the items that the text of the hold's output defines.
func ItemTexts(h msg.Hold, text string) []ItemText {
	if h.Items == nil {
		return nil
	}
	var out []ItemText
	for _, i := range itemsIn(text, h.Items.Prefix) {
		out = append(out, ItemText{i.id, strings.TrimSpace(strings.TrimLeft(i.text, ":.* "))})
	}
	return out
}

// Item is an item that an output defines, with what stands after each of its labels.
type Item struct {
	ItemText
	Labels map[string]string
}

// Items gives the items that the output of a hold defines, in their order; none for an output that is not there or says
// that it was skipped.
func Items(h msg.Hold, f sio.Files) ([]Item, error) {
	text, err := Text(f, h.In)
	if err != nil || h.Skip && says(line(text, "Skipped")) {
		return nil, err
	}
	var out []Item
	for _, t := range ItemTexts(h, text) {
		i := Item{t, map[string]string{}}
		for _, l := range h.Items.Labels {
			i.Labels[l.Name] = strings.TrimSpace(label(t.Text, l.Name, h.Items.Labels))
		}
		out = append(out, i)
	}
	return out, nil
}

// itemFaults gives the faults of the items a hold defines.
func itemFaults(h msg.Hold, text string) []string {
	i := h.Items
	items := itemsIn(text, i.Prefix)
	if len(items) == 0 {
		return []string{fmt.Sprintf(`%s has no item; write lines such as "- %s1: ...": %s`, h.In, i.Prefix, i.Says)}
	}
	var out []string
	if i.Results && len(openIn(h, text)) == len(items) {
		out = append(out, h.In+` has only open results: do the checks that you can do, and write "Result: pass" or "Result: fail"`)
	}
	for _, it := range items {
		id, body := it.id, it.text
		lead, labels := body, asWritten(i.Labels, body)
		for _, l := range labels {
			if at := labelAt(lead, l.Name); at >= 0 {
				lead = lead[:at]
			}
			switch value := label(body, l.Name, labels); {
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

// asWritten gives the labels with the names that the item body has: one from before the register's words (tripwire, fallback)
// counts as well, so an older output stays done.
func asWritten(labels []msg.Named, body string) []msg.Named {
	was := map[string]string{"Tripwire": "Sign", "Fallback": "Answer"}
	out := slices.Clone(labels)
	for i, l := range out {
		if old := was[l.Name]; old != "" && labelAt(body, l.Name) < 0 && labelAt(body, old) >= 0 {
			out[i].Name = old
		}
	}
	return out
}

// resultOpen is the result of a check that only the person can do.
const resultOpen = "open"

// openIn gives the items of a hold whose result is open.
func openIn(h msg.Hold, text string) []string {
	var out []string
	for _, i := range itemsIn(text, h.Items.Prefix) {
		if r := words(label(i.text, "Result", h.Items.Labels)); len(r) > 0 && r[0] == resultOpen {
			out = append(out, i.id)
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
		text, err := Text(f, h.In)
		if err != nil {
			continue
		}
		for _, id := range openIn(h, text) {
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
		text, err := Text(f, h.Command)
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

// Text gives the text of the file p, or of every text file below the folder p ("docs/"), joined; "" when missing. A
// document that SE keeps gives the text of its fields.
func Text(f sio.Files, p string) (string, error) {
	var out []string
	err := eachText(f, p, func(_, text string) {
		if form, ok := kept.Text(text); ok {
			text = form
		}
		out = append(out, text)
	})
	return strings.Join(out, "\n"), err
}

// eachText calls do with the text of the file p, or of every text file below the folder p, by its path.
func eachText(f sio.Files, p string, do func(p, text string)) error {
	return eachFile(f, strings.TrimSuffix(p, "/"), func(p string, b []byte, err error) error {
		switch {
		case errors.Is(err, sio.ErrNotFound):
			return nil
		case err == nil && !slices.Contains(b, 0) && !strings.HasSuffix(p, kept.HistorySuffix):
			do(p, strings.ReplaceAll(string(b), "\r\n", "\n"))
		}
		return err
	})
}

// eachFile calls do with the file p, or with every file below the folder p, but for what a build or a test run makes. For what
// is not there, or does not read, do gets the error. An error of do ends it.
func eachFile(f sio.Files, p string, do func(p string, b []byte, err error) error) error {
	b, err := f.Read(p)
	if err == nil {
		return do(p, b, nil)
	}
	names, lerr := f.List(p)
	switch {
	case lerr != nil && errors.Is(err, sio.ErrNotFound): // nothing is there, or it is a folder that does not read
		return do(p, nil, lerr)
	case lerr != nil:
		return do(p, nil, err)
	}
	for _, n := range names {
		if n = path.Base(n); slices.Contains(Junk(), n) {
			continue
		}
		if err := eachFile(f, p+"/"+n, do); err != nil {
			return err
		}
	}
	return nil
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
	level, fence := 0, keep.Fence{}
	var out []string
	for _, l := range strings.Split(text, "\n") {
		code := fence.In(l)
		if m := heading.FindStringSubmatch(l); m != nil && !code {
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

// found is an item where a text defines it.
type found struct {
	id   string
	text string // from its name to the next item, or to the next heading that is no item
	line int    // where it starts
}

var nextHeading = regexp.MustCompile(`(?m)^#{1,6}\s`)

// itemsIn gives the items of the prefix that a text defines, in their order: "- R1: ...", "### R1 ...", "**R1** ...",
// "| R1 | ...". Of an item that stands there twice the first counts.
func itemsIn(text, prefix string) []found {
	var out []found
	starts := regexp.MustCompile(`(?m)^[\s>#*|+-]*`+prefix+`([0-9]+)\b`).FindAllStringSubmatchIndex(text, -1)
	for i, m := range starts {
		n, _ := strconv.Atoi(text[m[2]:m[3]])
		id := prefix + strconv.Itoa(n)
		if slices.ContainsFunc(out, func(f found) bool { return f.id == id }) {
			continue
		}
		body := text[m[1]:]
		if i+1 < len(starts) {
			body = text[m[1]:starts[i+1][0]]
		}
		if h := nextHeading.FindStringIndex(body); h != nil {
			body = body[:h[0]]
		}
		out = append(out, found{id, body, 1 + strings.Count(text[:m[2]], "\n")})
	}
	return out
}

// itemIDs gives the ids of the items that a text defines, in their order.
func itemIDs(text, prefix string) []string {
	var out []string
	for _, i := range itemsIn(text, prefix) {
		out = append(out, i.id)
	}
	return out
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

// Defines says whether a document that the outputs of the process take their items from defines the item id. read gives the
// text of a file, "" for none.
func Defines(holds []msg.Hold, id string, read func(p string) string) bool {
	return slices.ContainsFunc(holds, func(h msg.Hold) bool {
		return slices.ContainsFunc(h.Names, func(n msg.HoldRef) bool {
			return strings.HasPrefix(id, n.Prefix) && slices.Contains(itemIDs(read(n.From), n.Prefix), id)
		})
	})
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
		for _, i := range itemsIn(text, h.Items.Prefix) {
			if !concrete.MatchString(label(i.text, l.Name, h.Items.Labels)) {
				out = append(out, Lack{i.id, i.line})
			}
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

// Named gives those of ids that the output of the hold has as its own, an item with a result or the name of a test (TestR3Limit,
// test_r3_limit), and those that only stand in it, as the word R3. A variable r3 is no such name.
func Named(h msg.Hold, f sio.Files, ids []string) (own, named []string, err error) {
	text, err := Text(f, h.In)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		prefix := strings.TrimRight(id, "0123456789")
		n := `0*` + strings.TrimPrefix(id, prefix)
		inName := regexp.MustCompile(`(?i:test|\bit)\w*?(?:\(\s*["'` + "`" + `])?(?:` + prefix + n + `(?:[^0-9]|$)|_` + strings.ToLower(prefix) + n + `(?:[^0-9A-Za-z]|$))`)
		switch {
		case h.Items != nil && slices.Contains(itemIDs(text, prefix), id), h.Tests == "fail" && inName.MatchString(text):
			own = append(own, id)
		case regexp.MustCompile(`(?:^|[^A-Z0-9])` + prefix + n + `(?:[^0-9]|$)|_` + strings.ToLower(prefix) + n + `(?:[^0-9A-Za-z]|$)`).MatchString(text):
			named = append(named, id)
		}
	}
	return own, named, nil
}

// Count gives how many items of the prefix the file p defines.
func Count(f sio.Files, p, prefix string) int {
	text, _ := Text(f, p) // a file that cannot be read defines none
	return len(itemIDs(text, prefix))
}

// Files gives how many files are below the folder p, without the folders that a build makes.
func Files(f sio.Files, p string) (n int) {
	_ = eachFile(f, strings.TrimSuffix(p, "/"), func(_ string, _ []byte, err error) error {
		if err == nil { // one that does not read does not count
			n++
		}
		return nil
	})
	return n
}
