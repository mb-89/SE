package sentinel

import (
	"bytes"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/msg"
	"se/internal/sentinel/line"
	"se/internal/sentinel/shell"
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
}

// maxOpen bounds the calls whose end nobody told.
const maxOpen = 64

// callOf names the call of a. The door puts the chat after each se of a line (line.WithChat), so the end of the call can have it.
func callOf(a *msg.Action) string {
	return a.Session + "\x00" + strings.ReplaceAll(strings.Join(a.Args, " "), " --chat "+quote.Word(a.Session), "")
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
	e.looks.mu.Lock()
	defer e.looks.mu.Unlock()
	if e.looks.open == nil || len(e.looks.open) >= maxOpen {
		e.looks.open = map[string]look{}
	}
	e.looks.open[callOf(a)] = look{was, sw, unknown}
}

// after looks at the guarded files that the call a named, now that it ended, and tells what changed, at the level that the rule had before it. It puts
// nothing back: the person can have changed the file while the call ran, by se cfg or in an editor. A text that HEAD has is Git's,
// which brought another branch.
func (e *Element) after(a *msg.Action, at Place) *msg.Verdict {
	pass := &msg.Verdict{Allow: true, Reason: "the call changed no guarded file"}
	e.looks.mu.Lock()
	from, ok := e.looks.open[callOf(a)]
	was := from.texts
	delete(e.looks.open, callOf(a))
	e.looks.mu.Unlock()
	if !ok || at.Files == nil {
		return pass
	}
	gits := func(p string, is []byte) bool {
		if at.VCS == nil {
			return false
		}
		b, err := at.VCS.Show("HEAD", p)
		return err == nil && sio.SameText(b, is)
	}
	var found []*msg.Verdict
	for _, w := range e.named(a, simple(a, at.Env)) {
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
		found = append(found, v)
	}
	if len(found) == 0 {
		return pass
	}
	return e.answerBy(a, found, at, from.sw, from.unknown)[0].(*msg.Verdict)
}
