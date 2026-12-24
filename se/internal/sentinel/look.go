package sentinel

import (
	"bytes"
	"cmp"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/keep/confirmed"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel/line"
	"se/internal/sentinel/shell"
	"se/internal/settings"
)

// The reader of lines knows the common programs that write a file. For any other one, the guarded files themselves tell what a call
// did: SE keeps their texts before a call whose line names one of them, and looks again after it.

// After is the act of an action that tells the end of a tool call which the sentinel let through.
const After = "after the call"

// looks are the calls that may still run and whose line names a guarded file, by their session and line, each with the texts before it.
type looks struct {
	mu   sync.Mutex
	open map[string]look
}

// look is what held before a call: the texts of the guarded files, and the settings of the rules, which the call can change.
type look struct {
	texts   map[string][]byte
	sw      map[string]*msg.Settings
	unknown error
	held    bool // the owner of the settings keeps their texts, to put them back
}

// maxOpen bounds the calls whose end nobody told.
const maxOpen = 64

// callOf names the call of a. The door puts the chat after each se of a line (line.WithChat), so the end of the call can have it.
func callOf(a *msg.Action) string {
	return a.Session + "\x00" + strings.ReplaceAll(strings.Join(a.Args, " "), " --chat "+sio.Quote(a.Session), "")
}

// named gives the guarded paths that the line of a names, or a folder of one, where a command can change them. A command that only
// shows or searches what it names cannot: a change of the file while it runs is the person's.
func (e *Element) named(a *msg.Action, runs []shell.Run) []line.Entry {
	lines := map[string]bool{strings.Join(a.Args, " "): true} // and those of the shells inside it
	for _, r := range runs {
		lines[r.Line] = true
	}
	var out []line.Entry
	for _, w := range e.writes {
		if w.Match == confirmed.Kept { // SE itself writes there while a call runs
			continue
		}
		in := func(text string) bool { return names(text, w.Match) }
		if !slices.ContainsFunc(slices.Collect(maps.Keys(lines)), in) {
			continue
		}
		shown := false // a harmless command names it
		changes := slices.ContainsFunc(runs, func(r shell.Run) bool {
			names := slices.ContainsFunc(r.Words, in)
			shown = shown || names
			return names && !line.Harmless(r.Words)
		})
		for l := range lines {
			cs, _ := shell.Split(l, false)
			changes = changes || slices.ContainsFunc(cs, func(c shell.Simple) bool { return slices.ContainsFunc(c.Redirects, in) })
		}
		if changes || !shown {
			out = append(out, w)
		}
	}
	return out
}

// names says whether the text names the guarded path p, something in it, or a folder above it as a whole: rm -rf .se. Another path
// in that folder, such as .se/scratch/x.py, is none.
func names(text, p string) bool {
	parts := strings.Split(strings.TrimSuffix(p, "/"), "/")
	for k := range parts {
		n := strings.Join(parts[:k+1], "/")
		for i := 0; ; i += len(n) {
			j := strings.Index(text[i:], n)
			if j < 0 {
				break
			}
			i += j
			rest := text[i+len(n):]
			if k+1 < len(parts) {
				rest = strings.TrimPrefix(rest, "/")
			}
			if rest == "" || !strings.ContainsRune(nameRunes, rune(rest[0])) && (k+1 == len(parts) || rest[0] != '.') {
				return true
			}
		}
	}
	return false
}

// nameRunes are the characters that go on with the name of a file.
const nameRunes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

// texts gives the text of each file of the guarded path w; no entry for one that is not there. The files port opens a file only when its
// size or time is another one than at the last look. nil: the file, or the folder w, is there and did not read, so nobody knows its text.
func texts(f sio.Files, w line.Entry) map[string][]byte {
	out := map[string][]byte{}
	ps := []string{w.Match}
	if strings.HasSuffix(w.Match, "/") {
		ns, err := f.List(path.Clean(w.Match))
		if err != nil {
			if !errors.Is(err, sio.ErrNotFound) {
				out[w.Match] = nil
			}
			return out
		}
		ps = nil
		for _, n := range ns {
			ps = append(ps, path.Join(w.Match, n))
		}
	}
	for _, p := range ps {
		switch b, err := f.Read(p); {
		case err == nil:
			out[p] = append([]byte{}, b...)
		case !errors.Is(err, sio.ErrNotFound):
			out[p] = nil
		}
	}
	return out
}

// before keeps the texts of the guarded files that the call a names. A call that names none costs nothing.
func (e *Element) before(a *msg.Action, runs []shell.Run, at Place) {
	if !shell.Shell(a.Tool) || at.Files == nil {
		return
	}
	was := map[string][]byte{}
	ws := e.named(a, runs)
	for _, w := range ws {
		maps.Copy(was, texts(at.Files, w))
	}
	if len(ws) == 0 {
		return
	}
	sw, unknown := e.switches(a.Session)
	held := e.hold(a, ws, sw, at)
	e.looks.mu.Lock()
	defer e.looks.mu.Unlock()
	if e.looks.open == nil || len(e.looks.open) >= maxOpen {
		e.looks.open = map[string]look{}
	}
	e.looks.open[callOf(a)] = look{was, sw, unknown, held}
}

// Holding gives the element the owner of the settings, which keeps their texts before a call and puts them back after it. nil: none does,
// and the look after a call only tells.
func (e *Element) Holding(ask func(name string, r *msg.Request) ([]msg.Message, error)) *Element {
	e.owner = ask
	return e
}

// ask sends the request name on the call a, which names the settings files ws, to the owner of the settings.
func (e *Element) ask(name string, a *msg.Action, ws []line.Entry, at Place, args map[string]any) ([]msg.Message, error) {
	args["call"], args["head"] = callOf(a), ""
	if at.VCS != nil && slices.ContainsFunc(ws, func(w line.Entry) bool { return w.Match == settings.ProjectFile }) {
		if b, err := at.VCS.Show("HEAD", settings.ProjectFile); err == nil {
			args["head"] = confirmed.Sum(b)
		}
	}
	ms, err := e.owner(name, &msg.Request{Type: "request", V: 1, Kind: name, Args: args, Actor: "agent", Session: a.Session})
	var r *msg.Refusal
	if errors.As(err, &r) {
		err = errors.New(r.Cause)
	}
	return ms, err
}

// hold asks the owner of the settings to keep the texts of its files that are in ws, where their rule stands at block, and says whether it does.
func (e *Element) hold(a *msg.Action, ws []line.Entry, sw map[string]*msg.Settings, at Place) bool {
	var paths []any
	for _, w := range ws {
		if l, _ := e.level(w.Rule, sw, at); settings.Holds(w.Match) && l == resolve.LevelBlock {
			paths = append(paths, w.Match)
		}
	}
	if e.owner == nil || len(paths) == 0 {
		return false
	}
	_, err := e.ask(settings.HoldName, a, ws, at, map[string]any{"paths": paths})
	return err == nil
}

// looksAgain is how often the element looks when the settings files change under its look.
const looksAgain = 3

// putBack asks the owner of the settings to put back what the call a changed in its files among ws, and gives the verdict of that; nil: they are as they may be.
// An error says why the owner told nothing of the call.
func (e *Element) putBack(a *msg.Action, ws []line.Entry, at Place) (v *msg.Verdict, err error) {
	ws = slices.DeleteFunc(slices.Clone(ws), func(w line.Entry) bool { return !settings.Holds(w.Match) })
	if e.owner == nil || len(ws) == 0 {
		return nil, nil
	}
	did := map[string]*msg.Item{}
	for range looksAgain {
		seen := map[string]any{}
		for _, w := range ws {
			for p, b := range texts(at.Files, w) {
				seen[p] = confirmed.Sum(b)
			}
		}
		ms, err := e.ask(settings.PutBackName, a, ws, at, map[string]any{"seen": seen})
		if err != nil {
			return nil, err
		}
		again := false
		maps.DeleteFunc(did, func(_ string, x *msg.Item) bool { return x.Fields["did"] == settings.Again })
		for _, m := range ms {
			if x, ok := m.(*msg.Item); ok {
				did[x.Path] = x
				again = again || x.Fields["did"] == settings.Again
			}
		}
		if !again {
			break
		}
	}
	if len(did) == 0 {
		return nil, nil
	}
	ps := slices.Sorted(maps.Keys(did))
	v = e.refusal(ws[max(0, slices.IndexFunc(ws, func(w line.Entry) bool { return strings.HasPrefix(ps[0], w.Match) }))].At(ps[0]), at)
	var says, person []string
	for _, p := range ps {
		field := func(k string) string { s, _ := did[p].Fields[k].(string); return s }
		kept := field("kept")
		switch {
		case field("did") != settings.Back:
			why := cmp.Or(field("why"), "it changes again and again")
			says = append(says, p+" changed while the call ran, and stays so ("+why+"): the person may have made the change")
			person = append(person, p+" changed while a command of the agent ran, and stays so; look at it")
		case did[p].Fields["gone"] == true:
			says = append(says, "SE took "+p+" away, for it was not there before the call; its text is in "+kept)
			person = append(person, "SE took "+p+" away, which came while a command of the agent ran; its text is in "+kept)
		case kept == "":
			says = append(says, "SE put "+p+" back, which was gone after the call")
			person = append(person, "SE put "+p+" back, which was gone after a command of the agent")
		default:
			says = append(says, "SE put "+p+" back as it was before the call, with each change that the person made with se cfg since; the other text is in "+kept+". An edit that the person made in an editor meanwhile comes back when they copy that file over "+p)
			person = append(person, "SE put "+p+" back, which changed while a command of the agent ran; the other text is in "+kept+". Was it your edit? Then copy that file over "+p)
		}
	}
	v.Cause += "; " + strings.Join(says, "; ") + "; tell the person"
	v.Person = strings.Join(person, "; ")
	return v, nil
}

// after looks at the guarded files that the call a named, now that it ended, at the level that the rule had before it. What changed in a
// settings file the owner of the settings puts back (putBack). For every other file it tells the change: the person can have made it. A
// text that HEAD has is Git's, which brought another branch.
func (e *Element) after(a *msg.Action, at Place) *msg.Verdict {
	pass := &msg.Verdict{Allow: true, Reason: "the call changed no guarded file"}
	e.looks.mu.Lock()
	from, ok := e.looks.open[callOf(a)]
	was := from.texts
	delete(e.looks.open, callOf(a))
	e.looks.mu.Unlock()
	if !shell.Shell(a.Tool) || at.Files == nil {
		return pass
	}
	ws := e.named(a, simple(a, at.Env))
	var found []*msg.Verdict
	var lost error        // why nobody put a settings file back
	if from.held || !ok { // no look: this process started while the call ran, or two calls have one line. The owner may know the call
		var v *msg.Verdict
		if v, lost = e.putBack(a, ws, at); v != nil {
			found = append(found, v)
		}
	}
	if !ok && len(found) > 0 { // it kept the texts, so the rule stood at block
		return e.answerBy(a, found, at, nil, nil)[0].(*msg.Verdict)
	}
	if !ok {
		return pass
	}
	gits := func(p string, is []byte) bool {
		if at.VCS == nil {
			return false
		}
		b, err := at.VCS.Show("HEAD", p)
		return err == nil && sio.SameText(b, is)
	}
	for _, w := range ws {
		if from.held && lost == nil && settings.Holds(w.Match) {
			continue
		}
		is := texts(at.Files, w)
		unknown := func(p string) bool { // before the call, or after it
			for _, ts := range []map[string][]byte{was, is} {
				for _, q := range []string{p, w.Match} {
					if b, there := ts[q]; there && b == nil {
						return true
					}
				}
			}
			return false
		}
		var changed []string
		for _, p := range slices.Sorted(maps.Keys(is)) {
			if b, there := was[p]; !unknown(p) && (!there || !bytes.Equal(b, is[p])) && !gits(p, is[p]) {
				changed = append(changed, p)
			}
		}
		for _, p := range slices.Sorted(maps.Keys(was)) {
			if _, there := is[p]; !there && !unknown(p) && (p == w.Match || strings.HasPrefix(p, w.Match)) {
				changed = append(changed, p)
			}
		}
		if len(changed) == 0 {
			continue
		}
		v := e.refusal(w.At(changed[0]), at)
		v.Cause += "; " + strings.Join(changed, ", ") + " changed while the call ran, and stays so: tell the person, who may have made the change"
		if from.held && settings.Holds(w.Match) {
			v.Cause += "; SE could not say that it put it back (" + lost.Error() + ")"
			v.Person = strings.Join(changed, ", ") + " changed while a command of the agent ran, and SE cannot say that it put it back; look at it"
		}
		found = append(found, v)
	}
	if len(found) == 0 {
		return pass
	}
	return e.answerBy(a, found, at, from.sw, from.unknown)[0].(*msg.Verdict)
}
