package state

import (
	"errors"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/git"
)

const (
	handoverPath   = "docs/handover.md"
	handoverFormat = "handover/1"
)

// End is the end of a session (the harness SessionEnd event; its reason is ev.Args). At a clear E2 writes the
// handover note and checkpoints it (E2 behaviour 13, F5); any other end needs nothing.
func End(x sio.IO, ev sio.Event) cli.Answer {
	if ev.Args != "clear" {
		return cli.Result("")
	}
	return Handover(x)
}

// Handover writes docs/handover.md (handover/1, C41: the open step, what was done, what is next) from the state and
// commits it alone on the work branch, with the `SE-Version:` trailer (C02). It has no `SE-Step:` trailer: the
// handover marks no step done, and the open step's files stay uncommitted. In a foreign project it does nothing
// (C13); on the default branch the note is written and stays uncommitted, with a warning (C02 error 4).
func Handover(x sio.IO) cli.Answer {
	if Mode(x) != "SE" {
		return cli.Result("")
	}
	st, err := ReadStatus(x)
	if err != nil {
		return unreadable(err, "check "+modelPath+", then se state")
	}
	if err := x.Files.Write(handoverPath, []byte(handoverText(st)), owner); err != nil {
		return cli.Fail("cannot write "+handoverPath+" ("+err.Error()+")", "check the folder docs/, then se state")
	}
	a := cli.Result("handover written: " + handoverPath).Report(st.Found...)
	if cause, fix, ok := onDefault(x.Git); ok {
		return a.Warn("handover not committed: "+cause, fix+", then commit "+handoverPath+" with a checkpoint")
	}
	changed, err := x.Git.Changed("HEAD")
	if err != nil || !slices.Contains(changed, handoverPath) {
		return a // the same note is committed already, or there is no commit to build on
	}
	if _, err := x.Git.Commit("handover", sio.Trailers{{Key: "SE-Version", Value: Version}}, []string{handoverPath}); err != nil {
		return a.Warn("handover not committed ("+git.Line(err)+")", "commit "+handoverPath+" with git")
	}
	a.Result += " and committed"
	return a
}

// handoverText gives the note: its format line, then its body.
func handoverText(st Status) string {
	return "---\nformat: " + handoverFormat + "\n---\n\n" + handoverBody(st) + "\n"
}

// handoverBody gives the open step, what was done and what is next.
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
	if st.Next != nil {
		next = st.Next.Label()
	}
	return "Open step: " + open + ".\nDone: " + done + ".\nNext: " + next + "."
}

// LastHandover gives the text of the last handover note without its front matter (F6: a session start reads it),
// or "" when there is none.
func LastHandover(f sio.Files) (string, error) {
	b, err := f.Read(handoverPath)
	if errors.Is(err, sio.ErrNotFound) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	lines := strings.Split(string(b), "\n")
	format, body := "", lines
	if strings.TrimSpace(lines[0]) == "---" {
		for i, l := range lines[1:] {
			if strings.TrimSpace(l) == "---" {
				body = lines[i+2:]
				break
			}
			if v, ok := strings.CutPrefix(l, "format:"); ok {
				format = strings.TrimSpace(v)
			}
		}
	}
	if err := api.Format(handoverPath, format, handoverFormat); err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.Join(body, "\n")), nil
}
