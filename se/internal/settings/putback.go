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

// Unsaid stands for the sum of se.yaml in the last commit where Git did not tell it.
const Unsaid = "?"

// Holds says whether the owner keeps the text of the guarded path p for the time of a call.
func Holds(p string) bool { return p == ProjectFile || p == chats }

// covers says whether the call named the settings file p.
func (h *hold) covers(p string) bool {
	_, ok := h.Files[p]
	return ok || h.Folder && strings.HasPrefix(p, chats)
}

// since gives the text that the file p had after the writes of the record r that came after b; nil: no file. An error: nobody can say.
func (b base) since(p string, r *confirmed.Record, edit confirmed.Edit) ([]byte, error) {
	switch {
	case r == nil && b.ID == "":
		return b.Text, nil
	case r == nil || b.ID != "" && b.ID != r.ID || b.N > r.N:
		return nil, errors.New("the record of the changes that the person confirmed was lost meanwhile")
	}
	ws := slices.DeleteFunc(slices.Clone(r.Writes), func(w confirmed.Write) bool { return w.N <= b.N })
	if len(ws) != r.N-b.N {
		return nil, errors.New("there were too many changes meanwhile")
	}
	text := b.Text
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
	o.Held.mu.Lock()
	defer o.Held.mu.Unlock()
	o.Held.load(o.Files)
	call, _ := r.Args["call"].(string)
	head, _ := r.Args["head"].(string)
	o.Held.expire(o.clock.Now())
	h := &hold{Call: call, From: o.clock.Now(), Head: head, Files: map[string]base{}}
	proof, err := o.steady(ProjectFile)
	if err != nil {
		return nil, err
	}
	h.Proof = proof.ID
	paths, _ := r.Args["paths"].([]any)
	if slices.Contains(paths, any(ProjectFile)) {
		h.Files[ProjectFile] = proof
	}
	if slices.Contains(paths, any(chats)) {
		h.Folder = true
		known, err := o.chatFiles()
		if err != nil {
			return nil, err
		}
		for _, p := range known {
			if h.Files[p], err = o.steady(p); err != nil {
				return nil, err
			}
		}
	}
	for p, b := range h.Files {
		b.Link = b.Text != nil && o.linked(p)
		h.Files[p] = b
	}
	for _, x := range o.Held.list { // it can have changed the file already, and then this text is no good one
		for p, b := range h.Files {
			if !x.covers(p) || x.Call == AnyCall { // those are renewed where the file changed between two calls
				continue
			}
			rec, _ := o.recorded(p)
			if want, err := x.Files[p].since(p, rec, o.edit); err != nil || confirmed.Sum(want) != confirmed.Sum(b.Text) {
				b.Doubt = "it was changed already when the call started, while another call ran"
				h.Files[p] = b
			}
		}
	}
	_ = o.Held.add(o.Files, h) // where the disk takes nothing it stands in the memory, until this process ends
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
			return base{Text: b, ID: r.ID, N: r.N}, nil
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
		if out.Text = is; r != nil {
			out.ID, out.N = r.ID, r.N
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
	o.Held.mu.Lock()
	defer o.Held.mu.Unlock()
	defer func() { _ = o.Held.save(o.Files) }()
	for _, h := range o.Held.list {
		if h.covers(p) {
			b := h.Files[p]
			b.Doubt = "SE cannot record a change that the person confirmed"
			h.Files[p] = b
		}
	}
	return o.Files.Update(p, ModuleName, func(b []byte) ([]byte, error) { return confirmed.Made(p, b, o.edit, steps) })
}

// putBack answers cfg/put-back at the end of a call: each settings file that is not what it was before, with the changes that the
// person confirmed since, gets that text. It answers for each file that it put back, that stays or that the sentinel looks at again.
//
// With tell, nothing says that the call changed the file, so the change stays and the old text is kept beside it. Two things go back all the
// same: a se.yaml without its mark, for SE checks nothing there, and one that is as in the last commit and lost a confirmed setting. With open the
// call may still run, and its texts stay held.
func (o *Service) putBack(r *msg.Request) ([]msg.Message, error) {
	if err := asked(r); err != nil {
		return nil, err
	}
	o.Held.mu.Lock()
	defer o.Held.mu.Unlock()
	o.Held.load(o.Files)
	word := func(k string) string { s, _ := r.Args[k].(string); return s }
	seen, _ := r.Args["seen"].(map[string]any)
	tell, _ := r.Args["tell"].(bool)
	open, _ := r.Args["open"].(bool)
	i := o.Held.find(word("call"), word("was"))
	if i < 0 {
		return nil, msg.Refuse(errid.SettingsNoHold, "SE has no text of the settings files from before the call",
			"the sentinel tells the start of a call before its end", "look at the settings files yourself")
	}
	h := o.Held.list[i]
	ps := map[string]bool{}
	for p := range h.Files {
		ps[p] = true
	}
	if h.Folder {
		now, _ := o.chatFiles() // an error: the files of before the call do not read either, and say it
		for _, p := range now {
			ps[p] = true
		}
	}
	var out []msg.Message
	again := false
	for _, p := range sorted(ps) {
		was, _ := seen[p].(string)
		x := o.back(h, p, was, word("head"), tell)
		if x == nil {
			continue
		}
		did := x.Fields["did"]
		if again = again || did == Again; did == Back {
			o.told(r, p, x)
		}
		out = append(out, x)
	}
	if !again && !open && h.Call != AnyCall {
		o.Held.list = slices.Delete(o.Held.list, i, i+1)
		_ = o.Held.save(o.Files)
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

// linked says whether the settings file p is a link.
func (o *Service) linked(p string) bool {
	_, _, err := o.Files.Look(p, 0)
	return err != nil && !errors.Is(err, sio.ErrNotFound)
}

// ofSE says whether b is the se.yaml of an SE project.
func ofSE(b []byte) bool { return b != nil && sio.MarkOf(b) != sio.Foreign }

// back looks at the settings file p after the call of h, puts it back where it must, and says what it did; nil: the file is as it may be.
// seen is the sum of the text that the sentinel saw, and head the one of the last commit.
func (o *Service) back(h *hold, p, seen, head string, tell bool) *msg.Item {
	b := h.Files[p]
	is, err := o.text(p)
	r, rerr := o.recorded(p)
	link := !b.Link && b.Text != nil && o.linked(p) // it leads to a text that can change with no word to SE
	if err == nil && rerr == nil && !link && confirmed.Sum(is) == confirmed.Sum(b.Text) && (is == nil) == (b.Text == nil) && (r == nil || r.N == b.N && r.ID == b.ID) {
		return nil // no lock where nothing changed
	}
	fields, wrote := map[string]any{}, 0
	displace := func(b []byte) (string, error) {
		to := displaced + confirmed.Flat(p) + "." + confirmed.Sum(b)[:8]
		if err := o.Files.Write(to, b, ModuleName); err != nil {
			return "", fmt.Errorf("SE cannot keep the text of %s (%w)", p, err)
		}
		return to, nil
	}
	err = o.locked(p, func(is []byte) ([]byte, error) {
		sum := confirmed.Sum(is)
		moved := p == ProjectFile && head != h.Head && head != Unsaid && h.Head != Unsaid // Git has another file in the last commit
		git := func(sum string) bool { return moved && sum == head }
		r, err := o.recorded(p)
		want := b.Text
		if err == nil {
			want, err = b.since(p, r, o.edit)
		}
		if err == nil && !link && confirmed.Sum(want) == sum && (want == nil) == (is == nil) {
			return nil, nil
		}
		gone := p == ProjectFile && !ofSE(is) && ofSE(b.Text)
		byGit := !link && (git(sum) || r != nil && brought(r, b.N, sum, git))
		if byGit && (h.Head == "" || confirmed.Sum(b.Text) == h.Head) { // Git brought it, and had the text from before
			return nil, nil
		}
		if sum != seen {
			fields["did"] = Again
			return nil, nil
		}
		fields["did"] = Stays
		first, _ := o.recorded(ProjectFile)
		switch { // in doubt nothing changes
		case byGit:
			err = errors.New("Git brought another " + p + ", and what was not committed in it is gone from there")
		case gone: // nothing is lost by the text from before, and without it SE checks nothing
			if err != nil {
				want, fields["less"] = b.Text, true
			}
			tell, err = false, nil
		case b.Doubt != "":
			err = errors.New(b.Doubt)
		case err != nil:
		case first == nil || first.ID != h.Proof:
			err = errors.New("the record of the changes that the person confirmed was lost meanwhile")
		case p == ProjectFile && head != h.Head:
			err = errors.New("Git brought another " + p + " meanwhile")
		case tell && sum == head && o.lost(p, r, is): // git checkout, stash or reset took it
			tell = false
		}
		if err != nil || tell {
			if want != nil && (link || confirmed.Sum(want) != sum) {
				fields["old"], _ = displace(want)
			}
			if err != nil {
				fields["why"] = err.Error()
			}
			return nil, nil
		}
		if is != nil {
			if fields["kept"], err = displace(is); err != nil {
				delete(fields, "kept")
				return nil, err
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

// lost says whether the text b of the file p lacks a setting that the person confirmed: the recorded steps would change it.
func (o *Service) lost(p string, r *confirmed.Record, b []byte) bool {
	if r == nil {
		return false
	}
	now := b
	for _, w := range r.Writes {
		for _, s := range w.Steps {
			if s.Do != confirmed.DoSet && s.Do != confirmed.DoReset && s.Do != confirmed.DoAdd {
				continue
			}
			if t, err := s.Apply(p, now, o.edit); err == nil { // keys that are there already do not go in twice
				now = t
			}
		}
	}
	return confirmed.Sum(now) != confirmed.Sum(b)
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
