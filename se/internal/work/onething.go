package work

import (
	"errors"
	"fmt"
	"strings"
	"time"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/tally"
	"se/internal/work/known"
)

// Need is the one decision that waits for the person (F7.e). Its zero value says that SE does not know.
type Need struct {
	known   bool
	Waiting int       // the issues that wait for the person: Q
	what    string    // the design or the output, with its issue, when one waits
	why     string    // why SE does not know; "" when it has no queue
	read    time.Time // when se-flow read the issues; zero: not known
}

// OneThing gives the need from v, the value work/packages, which se-flow read at the time read. It counts what Q counts.
// When more than one issue waits, it names none: se-flow has the order of the queue, and SE makes no second one.
func OneThing(v sio.Value, read time.Time) Need {
	q, err := tally.Queue(v)
	if err != nil { // a newer SE wrote it
		return unknown(err)
	}
	n, known := q.(int)
	if !known {
		return Need{}
	}
	need := Need{known: true, Waiting: n, read: read}
	for _, p := range of[*msg.Package](v) {
		if part := map[string]string{"input waiting": "the design of ", "output waiting": "the output of "}[p.State]; part != "" {
			need.what = part + p.Issue // Line says it when it is the only one
		}
	}
	return need
}

func unknown(err error) Need {
	if r := (*msg.Refusal)(nil); errors.As(err, &r) {
		return Need{why: r.Cause}
	}
	return Need{why: strings.Split(err.Error(), "\n")[0]}
}

// Line gives the last line of each answer of next/get.
func (n Need) Line() string {
	var l string
	switch {
	case n.why != "":
		return "need: not known: " + n.why
	case !n.known:
		return "need: none known, for this repository has no cards of se-flow"
	case n.Waiting == 0:
		l = "need: none"
	case n.Waiting == 1:
		l = "need: bless or send back " + n.what
	default:
		l = fmt.Sprintf("need: bless or send back an issue: %d wait for you, and the command waiting of se-flow names the most valuable one", n.Waiting)
	}
	if !n.read.IsZero() { // an old queue can miss what came since
		l += n.read.UTC().Format(" (se-flow read the issues on 2006-01-02 at 15:04 UTC)")
	}
	return l
}

// need gives the need of now. While Q is "?", work/packages can hold the queue of the repository that the origin named
// before: that is no need here.
func (m *Module) need() Need {
	v, err := m.Port.Read(known.PackagesName)
	if err != nil {
		return unknown(err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	n := OneThing(v, m.queued)
	if n.known && m.counts["Q"] == "?" {
		return Need{}
	}
	return n
}
