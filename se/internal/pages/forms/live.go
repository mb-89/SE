package forms

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"se/internal/errid"
	"se/internal/io/programs/quote"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/form"
	"se/internal/sedoc"
)

// A form that a person fills in at their own computer (IF4.h, UC21, DEC-U91). The local door shows it, for this module has no
// way to the network: it asks here for each page and each Save. What Save brings is read as a form that came back as a file, so
// there is one check. This module does nothing while no form is open, and nothing runs for one that is.

// The requests of an open form.
const (
	FilledName   = "pages/filled"
	ServedName   = "pages/served"
	doorPageName = "door/page"
)

// OpenFor is how long the address of a form lasts. It is the longest that the agent waits for it too (pages/filled).
const OpenFor = 2 * time.Hour

// after is how long a form that is complete takes one more Save: of words that somebody typed while the last one was under way,
// or of a second tab.
const after = time.Minute

// live is a form that is open in a browser, or may be.
type live struct {
	by    *msg.Request  // who asked for it: the answers are written for them
	page  string        // of the page list
	item  string        // the file of the document or item, or form.New
	to    string        // the file of something new
	until time.Time     // the address ends
	ends  time.Time     // of a form that is complete: it takes no Save any more
	saves []*msg.Answer // what came of each Save
	saved chan struct{} // closed at the next Save
}

// waitName names the wait for the Save after the first n. It opens no page: each user of the machine sees the words of a command
// that runs, and the key in the address is what keeps them out.
func waitName(key string, n int) string {
	sum := sha256.Sum256([]byte("wait " + key))
	name := hex.EncodeToString(sum[:8])
	if n == 0 {
		return name
	}
	return name + "." + strconv.Itoa(n)
}

// away says why the browser of the person does not reach this computer; "" when it does.
func away(env map[string]string) string {
	switch {
	case env["CLAUDE_CODE_REMOTE"] == "true":
		return "SE runs in a cloud session, and the browser on your computer does not reach it"
	case env["SSH_CONNECTION"] != "":
		return "SE runs on a computer that you reach over the network, and your browser does not reach its local port"
	}
	return ""
}

// show answers pages/form for a form that a person fills in: item is its document or item, page the form of something new, to its file.
func (w *Workspace) show(r *msg.Request, page, item, to string) ([]msg.Message, error) {
	l := &live{by: &msg.Request{Actor: r.Actor, Session: r.Session}, page: page, item: item, to: to, until: w.Clock.Now().Add(OpenFor)}
	if page == "" {
		e, err := w.find(r, item)
		if err != nil {
			return nil, msg.Refuse(errid.PagesFormGone, item+": "+err.Error(), "the ID of a document or an item, or its Markdown file", "check the ID or the file; for something new, se form form-<template> --to <file>")
		}
		if to != "" && to != e.Home {
			return nil, msg.Refuse(errid.PagesFormFile, "the form is for "+e.Home+", not for "+to, "the answers go into the file that the form was made for", "leave out --to")
		}
		l.page, l.item = form.PageOf(e.Template), e.Home
		if err := w.writable(e.Template, e.Home); err != nil {
			return nil, err
		}
	} else {
		l.item = form.New
		name := strings.TrimPrefix(page, "form-")
		if to == "" {
			return nil, msg.Refuse(errid.PagesFormFile, "the form is for a new "+name+", and no file is named for it", "a new document or item gets a file in the project", "name the file with --to, such as --to docs/"+name+".md")
		}
		if err := w.writable(w.templateOf(page), to); err != nil {
			return nil, err
		}
		if _, err := w.Files.Read(to); err == nil {
			return nil, msg.Refuse(errid.PagesFormFile, to+" is there already, and the form is for something new", "a file that is not there yet", "name another file with --to, or fill in what is there: se form "+quote.PathWord(to))
		}
	}
	if _, err := w.draw(l); err != nil { // what is wrong is said here, and not in the browser
		return nil, err
	}
	home := l.item
	if to != "" {
		home = to
	}
	why := w.Away
	if why == "" {
		a, err := w.door()
		if err == nil {
			w.open(a.Text, l)
			return []msg.Message{&msg.Answer{Text: "Fill in " + home + " in the browser on this computer: " + a.Link, Link: a.Link, NeedsPerson: true, Lines: []string{
				"press Save there: SE checks the answers and writes them into " + home,
				"the agent: give the person this link, then run in the background: se form wait " + waitName(a.Text, 0) + "; it ends when they press Save, and says what they filled in",
				"the link works on this computer only, until the form is complete, and " + strconv.Itoa(int(OpenFor.Hours())) + " hours at most"}}}, nil
		}
		why = "SE has no address for it here (" + err.Error() + ")"
	}
	file, err := w.file(r, l)
	if err != nil {
		return nil, err
	}
	back := "se form <the file>"
	if to != "" {
		back += " --to " + to
	}
	return []msg.Message{&msg.Answer{Text: "Fill in " + home + " as a file: " + file, Link: file, NeedsPerson: true, Lines: []string{
		why + ", so the form is a file",
		"the person: open the file in a browser, fill it in, press Save, and put the saved file into the chat",
		"the agent: give the person the file, and take the one that comes back with " + back}}}, nil
}

// writable refuses a file that a Save could not write: the person must not fill in a form for nothing.
func (w *Workspace) writable(template, file string) error {
	in, err := w.Files.Rel(file)
	if err != nil || in != file || !strings.HasSuffix(file, ".md") {
		return msg.Refuse(errid.PagesFormFile, file+" is no Markdown file of the project", "the answers go into a Markdown file of the project", "name one, such as docs/"+path.Base(strings.TrimSuffix(file, path.Ext(file)))+".md")
	}
	if _, item := sedoc.ItemName(template); item && w.Owners != nil && w.Owners.Owner(file) == "" {
		return msg.Refuse(errid.PagesFormFile, "SE writes no item outside its own folders, and "+file+" is outside", "an item that a form may change",
			"name a file under docs/; for an item that is outside, ask the person in the chat, and change the file")
	}
	return nil
}

// templateOf gives the template of the form page, "" for none.
func (w *Workspace) templateOf(page string) string {
	ts, _ := form.Templates(w.in) // draw says what is wrong with them
	for _, t := range ts {
		if form.PageOf(t.Ref) == page {
			return t.Ref
		}
	}
	return ""
}

// door asks the local door for an address.
func (w *Workspace) door() (*msg.Answer, error) {
	ms, err := w.Port.Call(doorPageName, &msg.Request{Kind: doorPageName, Actor: "agent", Args: map[string]any{}})
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if a, ok := ms[0].(*msg.Answer); ok {
			return a, nil
		}
	}
	return nil, fmt.Errorf("%s gave no address", doorPageName)
}

// open keeps the form l under its key, and drops those whose time is over.
func (w *Workspace) open(key string, l *live) {
	if w.live == nil {
		w.live = map[string]*live{}
	}
	for k, o := range w.live {
		if !w.Clock.Now().Before(o.until) {
			delete(w.live, k)
		}
	}
	l.saved = make(chan struct{})
	w.live[key] = l
}

// at gives the form with the key, or the refusal of one that is closed.
func (w *Workspace) at(key string) (*live, error) {
	l := w.live[key]
	if l == nil || !w.Clock.Now().Before(l.until) {
		delete(w.live, key)
		return nil, over("no form is open under this key")
	}
	return l, nil
}

// over is the refusal of a form that takes no more.
func over(cause string) error {
	return msg.Refuse(errid.PagesFormClosed, cause, "a form that is open: SE closes it once it is complete, after "+strconv.Itoa(int(OpenFor.Hours()))+" hours, or when SE starts again",
		"look into the document whether the answers are there; else make a new form with se form")
}

// draw gives the page of the form as the document is now.
func (w *Workspace) draw(l *live) ([]byte, error) {
	in := w.in
	in.Served = true
	in.Find = func(id string) (form.Existing, error) { return w.find(l.by, id) }
	ps, err := form.Pages(in)
	if err != nil {
		return nil, err
	}
	item := l.item
	if len(l.saves) > 0 && l.saves[len(l.saves)-1].Link != "" { // something new is there since the first Save
		item = l.saves[len(l.saves)-1].Link
	}
	for _, p := range ps {
		if p.Name == l.page {
			return p.Bytes(data.Ask{}, map[string]string{form.Item: item})
		}
	}
	return nil, msg.Refuse(errid.PagesUnknown, "SE has no form "+l.page, "the form of a template", "se help form; se form form-requirement --to <file> is one")
}

// file makes the form as a file, as se snapshot does.
func (w *Workspace) file(r *msg.Request, l *live) (string, error) {
	ask := *r
	ask.Kind, ask.Args = data.SnapshotName, map[string]any{"page": l.page, "choices": form.Item + "=" + l.item}
	ms, err := w.snapshot(&ask)
	if err != nil {
		return "", err
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok || a.Link == "" {
		return "", fmt.Errorf("the form %s gave no file", l.page)
	}
	return a.Link, nil
}

// saved is what the script of the page gets for a Save, as JSON.
type saved struct {
	Text  string   `json:"text"`
	Lines []string `json:"lines"`
	Open  bool     `json:"open"` // the form takes another Save
	// What the page stands on from now on, so that a correction is one, also in the file that the page makes when SE is gone.
	Home     string `json:"home"`
	Hash     string `json:"hash"`
	Instance string `json:"instance"`
}

// served answers the browser: the page, or what became of a Save.
func (w *Workspace) served(r *msg.Request) ([]msg.Message, error) {
	key, _ := r.Args["key"].(string)
	l, err := w.at(key)
	if err != nil {
		return nil, err
	}
	page, sent := r.Args["page"].(string)
	if done := !l.ends.IsZero(); done && (!sent || !w.Clock.Now().Before(l.ends)) { // it stays under its key, for an agent that waits only now
		return nil, over("the form is complete")
	}
	if !sent {
		b, err := w.draw(l)
		if err != nil {
			return nil, err
		}
		return []msg.Message{&msg.Answer{Text: string(b)}}, nil
	}
	to := l.to
	if sedoc.Meta([]byte(page), sedoc.HomeMeta) != "" { // something new has its file since the first Save
		to = ""
	}
	// The one who asked for the form gets the answers. The press proves no person (DEC-U22): an agent can open the address too.
	res, err := w.reader(l.by).Read([]byte(page), to)
	if err != nil {
		return nil, err
	}
	told := res.Answer()
	l.saves = append(l.saves, told)
	if l.ends.IsZero() && res.Item != "" && len(res.Problems) == 0 {
		l.ends = w.Clock.Now().Add(after)
	}
	close(l.saved)
	l.saved = make(chan struct{})

	says := saved{Text: strings.TrimSuffix(told.Text, ":"), Open: res.Item == "" || len(res.Problems) > 0, Home: res.Item} // in the words of a person: no number of an error
	if len(told.Lines) > 0 {
		says.Text += ", listed below."
	}
	for _, line := range told.Lines {
		says.Lines = append(says.Lines, strings.TrimPrefix(line, errid.PagesFormAnswer.String()+" "))
	}
	if says.Open {
		says.Text += " You can correct it here and press Save again."
	} else {
		says.Text += " The form is complete, and you can close this page."
	}
	says.Text += " An agent that waits for it goes on by itself. If nothing happens in the chat, write there that you filled in the form."
	if res.Item != "" {
		b, err := json.Marshal(res.base) // Marshal escapes <, so no value ends the block of the page
		if err != nil {
			return nil, err
		}
		says.Hash, says.Instance = sedoc.Hash(res.base), string(b)
	}
	b, err := json.Marshal(says)
	if err != nil {
		return nil, err
	}
	return []msg.Message{&msg.Answer{Text: string(b)}}, nil
}

// waited gives the form with the name of a wait, and how many Saves the caller has seen.
func (w *Workspace) waited(name string) (key string, seen int, err error) {
	name, count, more := strings.Cut(name, ".")
	if more {
		if seen, err = strconv.Atoi(count); err != nil || seen < 1 {
			return "", 0, over("no wait has this name")
		}
	}
	for key := range w.live {
		if waitName(key, 0) == name {
			return key, seen, nil
		}
	}
	return "", 0, over("no form is open under this name")
}

// filled answers pages/filled: it ends at the next Save that the name waits for.
func (w *Workspace) filled(r *msg.Request, gone <-chan struct{}) ([]msg.Message, error) {
	name, _ := r.Args["key"].(string)
	w.mu.Lock()
	defer w.mu.Unlock()
	key, seen, err := w.waited(name)
	if err != nil {
		return nil, err
	}
	l, err := w.at(key)
	if err != nil {
		return nil, err
	}
	for len(l.saves) <= seen {
		left := l.until.Sub(w.Clock.Now())
		if !l.ends.IsZero() {
			left = l.ends.Sub(w.Clock.Now())
		}
		if left <= 0 && !l.ends.IsZero() {
			return nil, over("the form is complete")
		}
		if left <= 0 {
			return nil, msg.Refuse(errid.PagesFormQuiet, "nobody pressed Save on the form in "+strconv.Itoa(int(OpenFor.Hours()))+" hours", "a person fills in the form and presses Save",
				"ask the person whether they still want to fill it in; se form gives a new link")
		}
		saved, late := l.saved, w.Clock.After(left)
		w.mu.Unlock()
		select {
		case <-saved:
		case <-gone:
		case <-late:
		}
		w.mu.Lock()
		select {
		case <-gone:
			return nil, over("SE starts again, and the form is closed with it")
		default:
		}
	}
	a := *l.saves[len(l.saves)-1]
	if l.ends.IsZero() {
		a.Lines = append(a.Lines[:len(a.Lines):len(a.Lines)], "the page is still open for a correction; to wait for that: se form wait "+waitName(key, len(l.saves)))
	}
	return []msg.Message{&a}, nil
}

// asked says what file names when it is no page that came back: a document or an item to fill in, or the form of something new.
func (w *Workspace) asked(file string, there bool) (page, item string) {
	base := path.Base(file)
	switch ext := strings.ToLower(path.Ext(base)); {
	case ext == ".html" || ext == ".htm":
		return "", ""
	case ext == ".md":
		return "", file
	case there || !idForm.MatchString(base):
		return "", ""
	case strings.HasPrefix(base, "form-"):
		return base, ""
	}
	return "", base
}
