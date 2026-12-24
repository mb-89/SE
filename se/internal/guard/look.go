package guard

import (
	"bytes"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
	"se/internal/settings"
)

// The reader of lines knows the common programs that write a file. For any other one, the guarded files themselves tell what a call
// did: SE keeps their texts before a call whose line names one of them, and looks again after it.

// After is the act of an action that tells the end of a tool call which the sentinel let through.
const After = "after the call"

// refusedFolder keeps the text of each change that SE took back, so that no work is lost.
const refusedFolder = ".se/refused/"

// looks are the calls that may still run and whose line names a guarded file, by their session and line, each with the texts before it.
type looks struct {
	mu   sync.Mutex
	open map[string]map[string][]byte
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
		in := func(text string) bool { // the first part of the path is enough: rm -rf .se
			for i, n := 0, strings.Split(w.Match, "/")[0]; ; i += len(n) {
				j := strings.Index(text[i:], n)
				if j < 0 {
					return false
				}
				if i += j; i+len(n) == len(text) || !strings.ContainsRune(nameRunes, rune(text[i+len(n)])) {
					return true
				}
			}
		}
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

// nameRunes are the characters that go on with the name of a file.
const nameRunes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

// texts gives the text of each file of the guarded path w; no entry for one that is not there, and nil for one, or a folder, that does
// not read: nobody can say then whether the call changed it. The files port opens a file only when its
// size or time is another one than at the last look.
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
	e.looks.mu.Lock()
	defer e.looks.mu.Unlock()
	if e.looks.open == nil || len(e.looks.open) >= maxOpen {
		e.looks.open = map[string]map[string][]byte{}
	}
	e.looks.open[callOf(a)] = was
}

// after looks at the guarded files that the call a named, now that it ended. A change is refused at the level of its rule: SE then
// puts the text of before back, keeps the refused one, and says both.
func (e *Element) after(a *msg.Action, at Place) *msg.Verdict {
	pass := &msg.Verdict{Allow: true, Reason: "the call changed no guarded file"}
	e.looks.mu.Lock()
	was, ok := e.looks.open[callOf(a)]
	delete(e.looks.open, callOf(a))
	e.looks.mu.Unlock()
	if !ok || at.Files == nil {
		return pass
	}
	runs := simple(a, at.Env)
	var found []*msg.Verdict
	back := map[string][]byte{} // what to put back; nil: the file was not there
	for _, w := range e.named(a, runs) {
		is := texts(at.Files, w)
		own := func(p string) bool { return p == w.Match || strings.HasPrefix(p, w.Match) }
		unread := func(p string) bool {
			return slices.ContainsFunc([]map[string][]byte{was, is}, func(m map[string][]byte) bool {
				one, there := m[p]
				all, folder := m[w.Match]
				return there && one == nil || folder && all == nil
			})
		}
		for _, p := range slices.Sorted(maps.Keys(is)) {
			if b, there := was[p]; !unread(p) && (!there || !bytes.Equal(b, is[p])) {
				back[p] = b
			}
		}
		for p, b := range was {
			if _, there := is[p]; own(p) && !there && !unread(p) {
				back[p] = b
			}
		}
		for _, p := range slices.Sorted(maps.Keys(back)) {
			if own(p) {
				found = append(found, e.refusal(w.At(p), at))
				break
			}
		}
	}
	if len(found) == 0 {
		return pass
	}
	v := e.answer(a, found, at)[0].(*msg.Verdict)
	if v.Allow {
		return v
	}
	var told []string
	for _, p := range slices.Sorted(maps.Keys(back)) {
		told = append(told, e.putBack(at.Files, p, back[p]))
	}
	v.Cause += "; " + strings.Join(told, "; ")
	return v
}

// putBack gives the guarded file p its text of before, nil for no file, and says so. The refused text stays in refusedFolder.
func (e *Element) putBack(f sio.Files, p string, was []byte) string {
	kept := ""
	b, err := f.Read(p)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "SE cannot read the refused text (" + err.Error() + "), so " + p + " stays as the call left it: tell the person"
	}
	if err == nil {
		to := refusedFolder + path.Base(p)
		if err := f.Write(to, b, process.ModuleName); err != nil {
			return "SE cannot keep the refused text (" + err.Error() + "), so " + p + " stays as the call left it: tell the person"
		}
		kept = ", and the refused text is in " + to
	}
	if was == nil {
		err = f.Remove(p, settings.ModuleName)
	} else {
		err = f.Write(p, was, settings.ModuleName)
	}
	if err != nil {
		return "SE cannot put " + p + " back (" + err.Error() + "): tell the person" + kept
	}
	return "SE put " + p + " back as it was before the call" + kept
}
