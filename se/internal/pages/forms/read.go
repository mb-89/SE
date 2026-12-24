// Package forms brings a filled form back into the project (PG2.2, IF5.b). It reads the answers of a returned page, asks
// the check of the template, takes each good answer and names each bad one. It has no check of its own.
package forms

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
	"se/process/pages/form"
)

// Module reads returned forms in one workspace.
type Module struct {
	Call func(name string, args map[string]any) (msg.Message, error) // an ask of the hub, for the person of the form
	Docs *sedoc.Service                                              // the templates of SE and of the project
}

// What a returned page may hold: more is no form that a person filled.
const (
	maxPage  = 4 << 20 // bytes
	maxNew   = 1000    // values that the document does not have yet
	maxShown = 50      // problems that the answer names
)

// Result is what became of a returned form.
type Result struct {
	Comment  string            // what the person wrote beside the fields, with their name; it goes into no file
	Item     string            // the file that got the answers; "" when nothing was written
	Saved    int               // how many answers were taken
	Problems []widgets.Problem // each bad answer with its place, in the order of the form

	base map[string]any // what the page stands on from now on: its answers, and for each that was not taken the value from before
}

// Text gives the result in one line for the person.
func (r Result) Text() string {
	n, bad := strconv.Itoa(r.Saved)+" answers", ""
	if r.Saved == 1 {
		n = "1 answer"
	}
	switch len(r.Problems) {
	case 0:
	case 1:
		bad = " 1 answer needs a look:"
	default:
		bad = " " + strconv.Itoa(len(r.Problems)) + " answers need a look:"
	}
	if r.Comment != "" {
		r.Comment = " " + r.Comment
	}
	if r.Item == "" {
		return "Saved nothing." + r.Comment + bad
	}
	return "Saved " + n + " in " + r.Item + "." + r.Comment + bad
}

// bad is a problem of a value, and whether the value is wrong: a missing one stops no other answer.
type bad struct {
	widgets.Problem
	wrong bool
}

// Read takes the answers of the returned form page. to is the file for a new document or item; "" takes the file that the
// page names. A comment on the form has no place in a file: it is a note of the person, so se note list and the next retro have
// it. Of a form that is refused SE keeps nothing, and the refusal says that there is a comment.
func (m *Module) Read(page []byte, to string) (Result, error) {
	res, err := m.read(page, to)
	who, says := comment(page)
	if says == "" {
		return res, err
	}
	if err != nil {
		var r *msg.Refusal
		if errors.As(err, &r) {
			no := *r
			no.Cause += "; the file also has a comment of " + who + ", which is not kept yet"
			return res, &no
		}
		return res, fmt.Errorf("%w; the file also has a comment of %s, which is not kept yet", err, who)
	}
	res.Comment = "Comment of " + who + `: "` + cut(says, maxComment) + `".`
	if _, err := m.Call(notesAdd, map[string]any{"text": cmp.Or(res.Item, sedoc.Meta(page, sedoc.HomeMeta), "a form") + ": comment of " + who + ": " + says}); err != nil {
		res.Comment += " It is kept nowhere (" + err.Error() + "): write it down."
	} else {
		res.Comment += " It is kept whole, as a note."
	}
	return res, nil
}

func (m *Module) read(page []byte, to string) (Result, error) {
	if len(page) > maxPage {
		return Result{}, msg.Refuse(errid.PagesFormNone, "the file is larger than any form of SE", "a form page that SE made, as it came back", "ask for the file again")
	}
	d, err := sedoc.Pull(page)
	if err != nil {
		return Result{}, msg.Refuse(errid.PagesFormNone, "the file is no form of SE: "+err.Error(), "a form page that SE made, as it came back",
			"ask for the file again, or send a new form")
	}
	was, _ := d.Instance.(map[string]any)
	answers, err := answersOf(page, was)
	if err != nil {
		return Result{}, err
	}
	home := sedoc.Meta(page, sedoc.HomeMeta)
	for _, s := range []string{home, d.Template} {
		if shown(s) != s {
			return Result{}, msg.Refuse(errid.PagesFormNone, "the file is no form of SE: it names "+shown(s), "a form page that SE made, as it came back", "send a new form")
		}
	}
	k, err := m.kind(d.Template)
	if err != nil {
		return Result{}, err
	}
	sent, homed := answers, home != ""
	home, now, err := m.target(k, d, home, to, answers)
	if err != nil {
		return Result{}, err
	}
	var others []widgets.Problem
	if homed && !follows(now.Instance, was, answers) { // somebody changed it since the form went out, such as the copy of another person
		answers, _ = join(was, now.Instance, answers, "", &others).(map[string]any)
	}
	if n := size(answers) - size(now.Instance); n > maxNew {
		return Result{}, msg.Refuse(errid.PagesFormNone, "the file brings "+strconv.Itoa(n)+" new answers", "at most "+strconv.Itoa(maxNew)+" in one form", "fill the form in parts")
	}

	found := k.check(answers)
	if !now.isNew {
		found = append(keeps(now.Instance, answers), slices.DeleteFunc(found, func(p bad) bool { return slices.Contains(form.Fixed, p.Pointer) })...)
	}
	order := func(string) []int { return nil }
	if fields, err := widgets.Fields(k.Schema(), answers); err == nil {
		order = func(p string) []int { return rank(fields, tokens(p)) }
	}
	slices.SortStableFunc(found, func(a, b bad) int { return slices.Compare(order(a.Pointer), order(b.Pointer)) })
	res, keep, wrong := Result{Problems: others}, answers, 0
	for _, p := range found {
		res.Problems = append(res.Problems, p.Problem)
		if p.wrong {
			wrong++
			keep, _ = back(keep, now.Instance, tokens(p.Pointer)).(map[string]any)
		}
	}
	if wrong > maxShown { // no person did that, and each further check costs time
		return res, nil
	}
	left := found
	if wrong > 0 {
		left = k.check(keep)
	}

	open, stops := false, false
	var before []bad
	for i, p := range left {
		if p.wrong && before == nil && !now.isNew { // a fault that stood there before stops nothing
			before = k.check(now.Instance)
		}
		open, stops = open || !p.wrong, stops || p.wrong && !slices.Contains(before, left[i])
	}
	if stops {
		return res, nil
	}
	res.Item, res.Saved, res.base = home, changed(now.Instance, keep), sent
	for _, p := range others {
		res.base, _ = back(res.base, was, tokens(p.Pointer)).(map[string]any)
	}
	for _, p := range found {
		if p.wrong {
			res.base, _ = back(res.base, was, tokens(p.Pointer)).(map[string]any)
		}
	}
	if res.Saved > 0 || now.isNew {
		if err := k.write(m, home, now, keep, open); err != nil {
			return Result{}, err
		}
	}
	return res, nil
}

// target gives the file that the answers go into, and what it holds now. home is the file that the page names, and to the
// one that the person names.
func (m *Module) target(k kind, d sedoc.Doc, home, to string, answers map[string]any) (string, stored, error) {
	if to = strings.ReplaceAll(to, `\`, "/"); to != "" {
		to = path.Clean(to)
	}
	switch {
	case home == "" && to == "":
		return "", stored{}, msg.Refuse(errid.PagesFormFile, "the form is for a new "+path.Base(k.Name)+", and no file is named for it", "a new document or item gets a file in the project",
			"name the file with --to, such as --to docs/"+path.Base(k.Name)+".md")
	case home != "" && to != "" && to != home:
		return "", stored{}, msg.Refuse(errid.PagesFormFile, "the form is for "+home+", not for "+to, "the answers go into the file that the form was made for", "leave out --to")
	case home != "":
		now, err := k.now(m, home)
		if err == nil && !k.fits(now.Template, d.Template) {
			err = stale(home)
		}
		return home, now, err
	}
	now, err := k.now(m, to)
	if err != nil { // nothing is there; a file that SE cannot read is refused at the write
		return to, stored{isNew: true, Instance: map[string]any{}}, nil
	}
	if !k.fits(now.Template, d.Template) || !follows(now.Instance, map[string]any{}, answers) {
		return "", stored{}, msg.Refuse(errid.PagesFormFile, to+" is there already, and the form is for something new", "a file that is not there yet",
			"name another file with --to, or make the form of "+to)
	}
	return to, now, nil
}

// keeps gives a problem for each value that the form shows and nobody changes in it, when the answers bring another one.
func keeps(now, answers map[string]any) []bad {
	var out []bad
	for _, p := range form.Fixed {
		k := strings.TrimPrefix(p, "/")
		if old := under(now, k); old != any(none{}) && !alike(old, under(answers, k)) {
			s, _ := old.(string)
			out = append(out, bad{widgets.Problem{Pointer: p, Text: "It stays " + shown(s) + ": SE gave it, and other files name it."}, true})
		}
	}
	return out
}

func tokens(p string) []string {
	if p == "" {
		return nil
	}
	return strings.Split(p[1:], "/")
}

var answersBlock = regexp.MustCompile(`(?s)<script type="application/json" id="se-answers">(.*?)</script>`)

// answersOf gives the answers of the page: the block se-answers (PG2.1). A page without it is a form that nobody drew
// fields on, and its document counts.
func answersOf(page []byte, was map[string]any) (map[string]any, error) {
	b := answersBlock.FindSubmatch(page)
	if b == nil {
		return was, nil
	}
	var out map[string]any
	if err := json.Unmarshal(b[1], &out); err != nil || out == nil {
		return nil, msg.Refuse(errid.PagesFormNone, "the answers in the file cannot be read", "the block se-answers with one JSON object",
			"open the file in a browser, press Save, and send that file")
	}
	return out, nil
}

// What a person wrote beside the fields (the page of process/pages/form).
var (
	whoField     = regexp.MustCompile(`<input id="se-who"[^>]*? value="([^"]*)"`)
	commentField = regexp.MustCompile(`(?s)<textarea id="se-comment"[^>]*>(.*?)</textarea>`)
)

// notesAdd is the request that keeps a note.
const notesAdd = "notes/add"

// maxComment is how much of a comment the answer shows.
const maxComment = 2000

// cut gives the first signs of a text, with a mark where more follows.
func cut(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most]) + "…"
	}
	return s
}

// comment gives the comment of the page in one line, whole, and who wrote it; "" for none.
func comment(page []byte) (who, says string) {
	text := func(re *regexp.Regexp) string {
		b := re.FindSubmatch(page)
		if b == nil {
			return ""
		}
		r := []rune(strings.Map(func(c rune) rune {
			if strconv.IsPrint(c) {
				return c
			}
			return ' '
		}, html.UnescapeString(string(b[1]))))
		return strings.Join(strings.Fields(string(r)), " ")
	}
	return cmp.Or(cut(text(whoField), 80), "somebody with no name"), text(commentField)
}

// changed counts the answers that differ from the document as it went out.
func changed(was, now map[string]any) int {
	before, n := map[string]string{}, 0
	for _, r := range sedoc.Rows(was, "") {
		before[r.Pointer] = r.Value
	}
	for _, r := range sedoc.Rows(now, "") {
		if v, ok := before[r.Pointer]; !ok || v != r.Value {
			n++
		}
		delete(before, r.Pointer)
	}
	return n + len(before)
}

// rank gives the place of the tokens of a pointer in the order of the form: the number of the field at each level, or the
// index of the item. What the template does not have comes last.
func rank(fields []widgets.Field, ts []string) []int {
	if len(ts) == 0 {
		return nil
	}
	if i, err := strconv.Atoi(ts[0]); err == nil {
		return append([]int{i}, rank(fields, ts[1:])...)
	}
	for i, f := range fields {
		if f.Name == strings.NewReplacer("~1", "/", "~0", "~").Replace(ts[0]) {
			return append([]int{i}, rank(f.Fields, ts[1:])...)
		}
	}
	return []int{len(fields)}
}
