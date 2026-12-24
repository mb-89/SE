package forms

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/sedoc"
	"se/process/pages/form"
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

// taking is among the choices of the answer to a Save while the form takes another one.
const taking = "open"

// live is a form that is open in a browser, or may be.
type live struct {
	by    *msg.Request // who asked for it: the answers are written for them
	page  string       // of the page list
	item  string       // the file of the document or item, or form.New
	to    string       // the file of something new
	until time.Time
	done  bool          // it is complete
	waits int           // who waits for Save
	saves []*msg.Answer // what came of each Save
	saved chan struct{} // closed at the next Save
}

// waitKey gives the key that waits for the Save after the first n: the address alone waits for the first.
func waitKey(key string, n int) string {
	if n == 0 {
		return key
	}
	return key + "." + strconv.Itoa(n)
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
		if _, isItem := sedoc.ItemName(e.Template); isItem && w.Owners != nil && w.Owners.Owner(e.Home) == "" { // else the person fills it in, and Save is refused
			return nil, msg.Refuse(errid.PagesFormFile, "SE writes no item outside its own folders, and "+e.Home+" is outside", "an item that a form may change",
				"ask the person in the chat, and change the file; or make the form of an item under docs/")
		}
	} else {
		l.item = form.New
		name := strings.TrimPrefix(page, "form-")
		if to == "" {
			return nil, msg.Refuse(errid.PagesFormFile, "the form is for a new "+name+", and no file is named for it", "a new document or item gets a file in the project", "name the file with --to, such as --to docs/"+name+".md")
		}
		if _, err := w.Files.Read(to); err == nil {
			return nil, msg.Refuse(errid.PagesFormFile, to+" is there already, and the form is for something new", "a file that is not there yet", "name another file with --to, or fill in what is there: se form "+to)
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
				"the agent: give the person this link, then run in the background: se form wait " + a.Text + "; it ends when they press Save, and says what they filled in",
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

// served answers the browser: the page, or what became of a Save.
func (w *Workspace) served(r *msg.Request) ([]msg.Message, error) {
	key, _ := r.Args["key"].(string)
	l, err := w.at(key)
	if err != nil {
		return nil, err
	}
	page, sent := r.Args["page"].(string)
	if l.done { // it stays under its key, for an agent that waits only now
		return nil, over("the form is complete")
	}
	if !sent {
		b, err := w.draw(l)
		if err != nil {
			return nil, err
		}
		return []msg.Message{&msg.Answer{Text: string(b)}}, nil
	}
	// The one who asked for the form gets the answers. The press proves no person (DEC-U22): an agent can open the address too.
	res, err := w.reader(l.by).Read([]byte(page), l.to)
	if err != nil {
		return nil, err
	}
	told := res.Answer()
	l.saves, l.done = append(l.saves, told), res.Item != "" && len(res.Problems) == 0
	waited := l.waits > 0
	close(l.saved)
	l.saved = make(chan struct{})

	says := *told // in the words of a person: no number of an error
	says.Text, says.Lines = strings.TrimSuffix(says.Text, ":"), nil
	if len(told.Lines) > 0 {
		says.Text += ", listed below."
	}
	for _, line := range told.Lines {
		says.Lines = append(says.Lines, strings.TrimPrefix(line, errid.PagesFormAnswer.String()+" "))
	}
	switch {
	case l.done:
		says.Text += " The form is complete, and you can close this page."
	default:
		says.Text += " You can correct it here and press Save again."
		says.Choices = []string{taking}
	}
	if waited {
		says.Text += " The agent goes on."
	} else {
		says.Text += " No agent waits for it: say in the chat that you filled in the form."
	}
	return []msg.Message{&says}, nil
}

// filled answers pages/filled: it ends at the next Save that the key waits for.
func (w *Workspace) filled(r *msg.Request, gone <-chan struct{}) ([]msg.Message, error) {
	ask, _ := r.Args["key"].(string)
	key, count, _ := strings.Cut(ask, ".")
	seen, _ := strconv.Atoi(count)
	w.mu.Lock()
	defer w.mu.Unlock()
	l, err := w.at(key)
	if err != nil {
		return nil, err
	}
	for len(l.saves) <= seen {
		if l.done {
			return nil, over("the form is complete")
		}
		saved, left := l.saved, l.until.Sub(w.Clock.Now())
		if left <= 0 {
			return nil, msg.Refuse(errid.PagesFormQuiet, "nobody pressed Save on the form in "+strconv.Itoa(int(OpenFor.Hours()))+" hours", "a person fills in the form and presses Save",
				"ask the person whether they still want to fill it in; se form gives a new link")
		}
		l.waits++
		w.mu.Unlock()
		select {
		case <-saved:
		case <-gone:
		case <-w.Clock.After(left):
		}
		w.mu.Lock()
		l.waits--
		select {
		case <-gone:
			return nil, over("SE starts again, and the form is closed with it")
		default:
		}
	}
	a := *l.saves[len(l.saves)-1]
	if !l.done {
		a.Lines = append(a.Lines[:len(a.Lines):len(a.Lines)], "the page is still open for a correction; to wait for that: se form wait "+waitKey(key, len(l.saves)))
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
