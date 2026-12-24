package settings

// This file puts a settings file back that the program of an agent changed. The sentinel says when a call starts and when it ended. The
// owner of the settings keeps the texts from before the call itself, so no request can bring a text of its own. What the person
// confirmed meanwhile stands in the record, and SE makes it again on the old text.

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep/confirmed"
	"se/internal/msg"
)

// The requests of the sentinel.
const (
	HoldName    = "cfg/hold"
	PutBackName = "cfg/put-back"
)

// displaced is the folder of the texts that SE took out of a settings file.
const displaced = confirmed.Kept + "kept/"

// What SE did with a file that a call changed: the field did of an answer to cfg/put-back.
const (
	Back  = "back"  // the text from before the call stands again
	Stays = "stays" // the change stays; why says for what reason
	Again = "again" // it is another text than the sentinel saw: it looks again
)

// Holds says whether the owner keeps the text of the guarded path p for the time of a call.
func Holds(p string) bool { return p == ProjectFile || p == chats }

// longest is how long a call may run and still get its text put back. Nobody tells the end of a call that the person refused.
const longest = time.Hour

// mostHeld bounds the calls whose end nobody told.
const mostHeld = 64

// hold is what the settings files were before a call.
type hold struct {
	call   string
	from   time.Time
	head   string // the sum of se.yaml in the last commit
	files  map[string]base
	folder bool   // the call named the folder of the chats: a file that is not in files was not there
	proof  string // the ID of the record of se.yaml: when it changed, records were lost
}

// base is one settings file before a call. id and n say which writes its text has.
type base struct {
	text  []byte // nil: no file
	id    string
	n     int
	doubt string // why nothing may be put back
}

// covers says whether the call named the settings file p.
func (h *hold) covers(p string) bool {
	_, ok := h.files[p]
	return ok || h.folder && strings.HasPrefix(p, chats)
}

// since gives the text that the file p had after the writes of the record r that came after b; nil: no file. An error: nobody can say.
func (b base) since(p string, r *confirmed.Record, edit confirmed.Edit) ([]byte, error) {
	switch {
	case r == nil && b.id == "":
		return b.text, nil
	case r == nil || b.id != "" && b.id != r.ID || b.n > r.N:
		return nil, errors.New("the record of the changes that the person confirmed was lost meanwhile")
	}
	ws := slices.DeleteFunc(slices.Clone(r.Writes), func(w confirmed.Write) bool { return w.N <= b.n })
	if len(ws) != r.N-b.n {
		return nil, errors.New("there were too many changes meanwhile")
	}
	text := b.text
	for _, w := range ws {
		for _, s := range w.Steps {
			if s.Do == confirmed.DoNew && text != nil {
				continue // the text from before the call has these settings
			}
			now, err := s.Apply(p, text, edit)
			if err != nil {
				return nil, fmt.Errorf("a change that the person confirmed does not fit the text from before the call (%w)", err)
			}
			text = now
		}
	}
	return text, nil
}

// asked refuses a request that another module than the sentinel sends: it could choose when a settings file goes back. The hub stamps the
// source, and holds a module of SE to its ports; a program that speaks to the hub by itself says who it is.
func asked(r *msg.Request) error {
	if r.Source == "sentinel" {
		return nil
	}
	return msg.Refuse(errid.SettingsPersonOnly, "only the sentinel asks "+r.Kind+", and "+cmp.Or(r.Source, "nobody")+" did",
		"the sentinel puts back what a call of an agent changed", "type /se:cfg set in the chat, or change the file in an editor")
}

// hold answers cfg/hold: it keeps the texts that the settings files have now, before a call.
func (o *Service) hold(r *msg.Request) ([]msg.Message, error) {
	if err := asked(r); err != nil {
		return nil, err
	}
	if len(o.files()) == 0 {
		return nil, msg.Refuse(errid.SettingsNoProject, "this folder is no SE project: SE keeps no settings here",
			ProjectFile+" at the top of the project, with the key project:", "se new makes it an SE project")
	}
	o.holding.Lock()
	defer o.holding.Unlock()
	call, _ := r.Args["call"].(string)
	head, _ := r.Args["head"].(string)
	now := o.clock.Now()
	h := &hold{call: call, from: now, head: head, files: map[string]base{}}
	proof, err := o.steady(ProjectFile)
	if err != nil {
		return nil, err
	}
	h.proof = proof.id
	paths, _ := r.Args["paths"].([]any)
	if slices.Contains(paths, any(ProjectFile)) {
		h.files[ProjectFile] = proof
	}
	if slices.Contains(paths, any(chats)) {
		h.folder = true
		known, err := o.chatFiles()
		if err != nil {
			return nil, err
		}
		for _, p := range known {
			if h.files[p], err = o.steady(p); err != nil {
				return nil, err
			}
		}
	}
	o.held = slices.DeleteFunc(o.held, func(x *hold) bool { return now.Sub(x.from) > longest })
	for _, x := range o.held { // it can have changed the file already, and then this text is no good one
		for p, b := range h.files {
			if !x.covers(p) {
				continue
			}
			rec, _ := o.recorded(p)
			if want, err := x.files[p].since(p, rec, o.edit); err != nil || confirmed.Sum(want) != confirmed.Sum(b.text) {
				b.doubt = "it was changed already when the call started, while another call ran"
				h.files[p] = b
			}
		}
	}
	o.held = append(o.held[max(0, len(o.held)+1-mostHeld):], h)
	return []msg.Message{&msg.Answer{Type: "answer", V: 1, Text: "SE holds the settings files"}}, nil
}

// chatFiles gives the files of the chats that are there, or have a record. The records come first: a file that comes between the two
// looks has its write in one of them.
func (o *Service) chatFiles() ([]string, error) {
	out := map[string]bool{}
	for _, dir := range []string{confirmed.Kept, chats} {
		ns, err := o.Files.List(dir)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		for _, n := range ns {
			if dir == confirmed.Kept {
				chat, ok := strings.CutPrefix(n, confirmed.Flat(chats))
				if n = strings.TrimSuffix(chat, ".json"); !ok {
					continue
				}
			}
			if strings.HasSuffix(n, ".yaml") && !strings.HasPrefix(n, ".") {
				out[chats+n] = true
			}
		}
	}
	return sorted(out), nil
}

// text gives the text of the file p; nil: no file.
func (o *Service) text(p string) ([]byte, error) {
	b, err := o.Files.Read(p)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	return append([]byte{}, b...), nil
}

// recorded gives the record of the file p; nil: it has none.
func (o *Service) recorded(p string) (*confirmed.Record, error) {
	r, err := confirmed.Read(o.Files, p)
	if errors.Is(err, confirmed.ErrNone) {
		return nil, nil
	}
	return r, err
}

// steady gives the text of the file p and the last write that it has, of one moment. A write records first and changes the file then: when
// the last recorded text is the one there, none is between the two, and no lock is needed.
func (o *Service) steady(p string) (base, error) {
	if r, err := o.recorded(p); err == nil && r != nil {
		b, err := o.text(p)
		if err != nil {
			return base{}, err
		}
		again, _ := o.recorded(p)
		if again != nil && again.ID == r.ID && again.N == r.N && (len(r.Writes) == 0 || r.Writes[len(r.Writes)-1].Now == confirmed.Sum(b)) {
			return base{text: b, id: r.ID, n: r.N}, nil
		}
	}
	var out base
	err := o.locked(p, func(is []byte) ([]byte, error) {
		r, err := o.recorded(p)
		if err != nil {
			return nil, err
		}
		if r == nil && is != nil {
			r = confirmed.New()
			if err := r.Save(o.Files, p); err != nil {
				return nil, err
			}
		}
		if out.text = is; r != nil {
			out.id, out.n = r.ID, r.N
		}
		return nil, nil
	})
	return out, err
}

// locked is Files.Update of a settings file, which tells an empty file, as no nil, from none.
func (o *Service) locked(p string, change func(is []byte) ([]byte, error)) error {
	return o.Files.Update(p, ModuleName, func(is []byte) ([]byte, error) {
		if is == nil {
			if _, err := o.Files.Read(p); err == nil {
				is = []byte{}
			}
		}
		return change(is)
	})
}

// unrecorded makes the steps of the person in the file p, which has no record that SE can write. No call that runs gets that file put back.
func (o *Service) unrecorded(p string, steps []confirmed.Step) error {
	o.holding.Lock()
	defer o.holding.Unlock()
	for _, h := range o.held {
		if h.covers(p) {
			b := h.files[p]
			b.doubt = "SE cannot record a change that the person confirmed"
			h.files[p] = b
		}
	}
	return o.Files.Update(p, ModuleName, func(b []byte) ([]byte, error) { return confirmed.Made(p, b, o.edit, steps) })
}

// putBack answers cfg/put-back at the end of a call: each settings file that is not what it was before, with the changes that the
// person confirmed since, gets that text. It answers for each file that it put back, that stays or that the sentinel looks at again.
func (o *Service) putBack(r *msg.Request) ([]msg.Message, error) {
	if err := asked(r); err != nil {
		return nil, err
	}
	o.holding.Lock()
	defer o.holding.Unlock()
	call, _ := r.Args["call"].(string)
	head, _ := r.Args["head"].(string)
	seen, _ := r.Args["seen"].(map[string]any)
	i := len(o.held) - 1
	for ; i >= 0 && o.held[i].call != call; i-- {
	}
	if i < 0 {
		return nil, msg.Refuse(errid.SettingsNoHold, "SE has no text of the settings files from before the call",
			"the sentinel tells the start of a call before its end", "look at the settings files yourself")
	}
	h := o.held[i]
	ps := map[string]bool{}
	for p := range h.files {
		ps[p] = true
	}
	if h.folder {
		now, _ := o.chatFiles() // an error: the files of before the call do not read either, and say it
		for _, p := range now {
			ps[p] = true
		}
	}
	var out []msg.Message
	again := false
	for _, p := range sorted(ps) {
		was, _ := seen[p].(string)
		x := o.back(h, p, was, head)
		if x == nil {
			continue
		}
		did := x.Fields["did"]
		if again = again || did == Again; did == Back {
			o.told(r, p, x)
		}
		out = append(out, x)
	}
	if !again {
		o.held = slices.Delete(o.held, i, i+1)
	}
	if len(out) > 0 {
		_ = o.Follow()
	}
	return out, nil
}

// told appends to the log that SE put the file p back, with the place of the other text: the answer can come too late for the hook.
func (o *Service) told(r *msg.Request, p string, x *msg.Item) {
	text := "SE put " + p + " back after a call of an agent"
	if k, _ := x.Fields["kept"].(string); k != "" {
		text += "; the other text is in " + k
	}
	_, _ = o.Port.Call("log/append", &msg.Log{Session: cmp.Or(r.Session, "shell"), Kind: "operation", Text: text})
}

// back looks at the settings file p after the call of h, puts it back where it must, and says what it did; nil: the file is as it may be.
// seen is the sum of the text that the sentinel saw, and head the one of the last commit.
func (o *Service) back(h *hold, p, seen, head string) *msg.Item {
	b := h.files[p]
	is, err := o.text(p)
	r, rerr := o.recorded(p)
	if err == nil && rerr == nil && confirmed.Sum(is) == confirmed.Sum(b.text) && (is == nil) == (b.text == nil) && (r == nil || r.N == b.n && r.ID == b.id) {
		return nil // no lock where nothing changed
	}
	fields, wrote := map[string]any{}, 0
	err = o.locked(p, func(is []byte) ([]byte, error) {
		git := func(sum string) bool { return p == ProjectFile && head != "" && sum == head }
		if git(confirmed.Sum(is)) { // Git brought it
			return nil, nil
		}
		r, err := o.recorded(p)
		var want []byte
		if err == nil {
			want, err = b.since(p, r, o.edit)
		}
		if err == nil && confirmed.Sum(want) == confirmed.Sum(is) && (want == nil) == (is == nil) {
			return nil, nil
		}
		if r != nil && brought(r, b.n, confirmed.Sum(is), git) {
			return nil, nil
		}
		if confirmed.Sum(is) != seen {
			fields["did"] = Again
			return nil, nil
		}
		fields["did"] = Stays
		first, _ := o.recorded(ProjectFile)
		switch { // in doubt nothing changes
		case b.doubt != "":
			err = errors.New(b.doubt)
		case err != nil:
		case first == nil || first.ID != h.proof:
			err = errors.New("the record of the changes that the person confirmed was lost meanwhile")
		case p == ProjectFile && head != h.head:
			err = errors.New("Git brought another " + p + " meanwhile")
		}
		if err != nil {
			return nil, err
		}
		kept := ""
		if is != nil {
			kept = displaced + confirmed.Flat(p) + "." + confirmed.Sum(is)[:8]
			if err := o.Files.Write(kept, is, ModuleName); err != nil {
				return nil, fmt.Errorf("SE cannot keep the text that is there (%w)", err)
			}
		}
		if r == nil {
			r = confirmed.New()
		}
		did := confirmed.Step{Do: confirmed.DoBack, Text: want}
		if want == nil {
			did = confirmed.Step{Do: confirmed.DoGone}
		}
		r.Add(is, want, []confirmed.Step{did})
		if err := r.Save(o.Files, p); err != nil {
			return nil, fmt.Errorf("SE cannot record what it does (%w)", err)
		}
		wrote = r.N
		fields["did"] = Back
		if kept != "" {
			fields["kept"] = kept
		}
		if want == nil {
			fields["gone"] = true
			return nil, o.Files.Remove(p, ModuleName)
		}
		return want, nil
	})
	if err != nil {
		if wrote > 0 {
			confirmed.TakeBack(o.Files, p, ModuleName, wrote)
		}
		fields = map[string]any{"did": Stays, "why": err.Error()}
	}
	if len(fields) == 0 {
		return nil
	}
	return &msg.Item{Type: "item", V: 1, Path: p, Hash: cmp.Or(confirmed.Sum(is), "none"), Fields: fields}
}

// brought says whether Git brought a text while the call ran and each later change of it is one that the person confirmed: the writes
// of the record after n lead from a text of Git to the one with the sum is.
func brought(r *confirmed.Record, n int, is string, git func(sum string) bool) bool {
	for _, w := range slices.Backward(r.Writes) {
		if w.N <= n || w.Now != is {
			return false
		}
		if git(w.Was) {
			return true
		}
		is = w.Was
	}
	return false
}
