package state

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/keep"
	wstate "se/internal/work/state"
)

const (
	handoverPath   = ".se/handover.md"
	handoverFormat = "handover/1"
)

// End is the end of a session (the harness SessionEnd event; its reason is ev.Args). At a clear E2 writes the
// handover note (E2 behaviour 13, F5); any other end needs nothing.
func End(x doorset.IO, ev sio.Event) cli.Answer {
	if ev.Args != "clear" {
		return cli.Result("")
	}
	return Handover(x)
}

// Handover writes the local handover note .se/handover.md (handover/1, C41: the open step, what was done, what is
// next) from the state. The note stays on this machine and is never committed (HND1, the person's decision of
// 20 Dec): its front matter names the commit it was written at (head:), so se next can tell whether a checkpoint
// followed it. In a foreign project it does nothing (C13).
func Handover(x doorset.IO) cli.Answer {
	if Mode(x) != "SE" {
		return cli.Result("")
	}
	st, err := ReadStatus(x)
	if err != nil {
		return unreadable(err, "check "+ModelPath+", then se state")
	}
	head := ""
	if c, err := x.VCS.Head("HEAD"); err == nil {
		head = c.ID
	}
	was, err := x.Files.Read(handoverPath)
	if err == nil || errors.Is(err, sio.ErrNotFound) { // a note that cannot be read stays
		err = keep.Replace(x.Files, handoverPath, owner, was, []byte(handoverText(st, head, byHand(was))))
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+handoverPath+" ("+err.Error()+")", "check the folder .se/, then se state")
	}
	return cli.Result("handover written: " + handoverPath + " (local, not committed)").Report(st.Found...)
}

// IsHandoverFile says whether p is a handover file that must never be committed (HND1): docs/handover.md, or a
// file named HANDOVER.md or handover.md (any case) in any folder. SE's local note in .se/ is none: Git ignores it.
func IsHandoverFile(p string) bool {
	p = path.Clean(strings.ReplaceAll(p, "\\", "/"))
	if strings.HasPrefix(p, ".se/") {
		return false
	}
	return strings.EqualFold(path.Base(p), "handover.md")
}

// before heads the text of the note that somebody wrote in the place of SE's own. It stays until a start has shown it (shown), or for as
// long as somebody changes the note.
const before = "The note before this one:"

// shown is the key that a start puts into the note when it gave the kept text to a session.
const shown = "shown"

// shownLine is its line.
const shownLine = shown + ": a start gave it to a session"

// ownKeys are the lines of the front matter of a note as SE writes them, and their marks.
var ownKeys = regexp.MustCompile(`^(?:format: handover/1|head: [0-9a-f]{40,64}|(sum|state): ([0-9a-f]{8})|(shown): a start gave it to a session|---|)$`)

// byHand gives the text that the next note keeps of the note b: all of it when it is not as SE wrote it (sum), else the text that it
// keeps itself and no start has shown. A line of the front matter that is none of SE's comes with it.
func byHand(b []byte) string {
	f, _ := keep.Cut(b)
	body, marks, own := strings.Trim(keep.Plain(f.Body), "\n"), map[string]string{}, []string{}
	for _, l := range strings.Split(keep.LF(f.Head+f.Close), "\n") {
		if m := ownKeys.FindStringSubmatch(l); m != nil {
			marks[m[1]+m[3]] = m[2]
		} else {
			own = append(own, l)
		}
	}
	_, seen := marks[shown]
	if marks["sum"] == sumOf(body) {
		if _, body, _ = strings.Cut(body, "\n"+before+"\n"); seen {
			body = ""
		}
	} else if lines := strings.SplitAfterN(body, "\n", 4); len(lines) == 4 && marks["state"] == sumOf(strings.TrimSpace(strings.Join(lines[:3], ""))) {
		body = strings.TrimPrefix(strings.Trim(lines[3], "\n"), before+"\n") // somebody added to it: the lines of SE come anew
	}
	return strings.Trim(strings.Join(own, "\n")+"\n\n"+strings.Trim(body, "\n"), "\n")
}

// tellShown writes into the note b that a start has shown the text it keeps. Where that fails, or another note is there now, the text stays
// for the next start.
func tellShown(files sio.Files, b []byte) {
	f, ok := keep.Cut(b)
	if !ok || !strings.Contains(keep.LF(f.Body), "\n"+before+"\n") || strings.Contains(keep.LF("\n"+f.Head), "\n"+shown+": ") {
		return
	}
	f.Head += shownLine + keep.EOL(f.Open)
	_ = keep.Replace(files, handoverPath, owner, b, f.Bytes())
}

// sumOf is the mark of a text that SE wrote.
func sumOf(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:4])
}

// handoverText gives the note: its format line, the commit it was written at and the marks of its text (sum) and of the
// three lines of SE in it (state), then its body, and the text kept of the note before it.
func handoverText(st Status, head, kept string) string {
	said := handoverBody(st)
	body := said
	if kept != "" {
		body += "\n\n" + before + "\n\n" + kept
	}
	front := "format: " + handoverFormat + "\n"
	if head != "" {
		front += "head: " + head + "\n"
	}
	return "---\n" + front + "sum: " + sumOf(body) + "\nstate: " + sumOf(said) + "\n---\n\n" + body + "\n"
}

// handoverParts are what a handover must hold for the next session: each is a line of its own, "Next: 6.1.". The help entry
// handover (se/internal/work/module.yaml) says what each is for. More text may stand beside them.
func handoverParts() []string { return []string{"Open step", "Done", "Next"} }

// handoverLacks gives the parts that the handover text does not say.
func handoverLacks(text string) (out []string) {
	for _, p := range handoverParts() {
		if !slices.ContainsFunc(strings.Split(text, "\n"), func(l string) bool {
			said, ok := strings.CutPrefix(strings.TrimSpace(l), p+":")
			return ok && strings.Trim(said, " .") != ""
		}) {
			out = append(out, p)
		}
	}
	return out
}

// handoverBody gives the open step, what was done and what is next (handoverParts).
func handoverBody(st Status) string {
	open := "none"
	if len(st.Open) > 0 {
		var parts []string
		for _, id := range st.Open {
			parts = append(parts, id+" (changed: "+strings.Join(st.Changed[id], ", ")+")")
		}
		open = strings.Join(parts, "; ")
	}
	done := "none"
	if len(st.Done) > 0 {
		done = st.ranges(st.Done)
	}
	next := "none, the work is done"
	if st.Flow {
		next = "the flow has it"
	} else if st.Next != nil {
		next = st.Next.Label()
	}
	return "Open step: " + open + ".\nDone: " + done + ".\nNext: " + next + "."
}

// LastHandover gives the text of the last handover note without its front matter (F6: a session start reads it),
// or "" when there is none.
// b is the note as it was read.
func LastHandover(f sio.Files) (text string, b []byte, err error) {
	b, err = f.Read(handoverPath)
	if errors.Is(err, sio.ErrNotFound) {
		return "", nil, nil
	} else if err != nil {
		return "", nil, err
	}
	keys, body := wstate.FrontMatter(b)
	if err := api.Format(handoverPath, keys["format"], handoverFormat); err != nil {
		return "", nil, err
	}
	return strings.TrimSpace(body), b, nil
}
