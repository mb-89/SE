// Package edits is what SE says of the tests after an edit, and the runs of them in the background once the files are quiet (CK3.3).
package edits

import (
	"errors"
	"sync"
	"time"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/module/host"
	"se/internal/sentinel/sentinelname"
	"se/internal/testsel"
)

// Kept is what stays of one project between two edits.
type Kept struct {
	lists testsel.Listings
	look  sync.Mutex // held by view
	seen  sio.Files  // the files as the last edit saw them (view)
	mark  string     // of the index, before seen
}

// view gives the files of x after the edit of the file p, for one look at the tests that it affects. The packages build from
// most of the code, and each look would ask the disk for each file of it. The index names what changed since the last
// look: only these are asked for again. Without an index each file is.
func (k *Kept) view(x sio.IO, p string) sio.Files {
	k.look.Lock()
	defer k.look.Unlock()
	c, err := testsel.Since(x, k.mark)
	if err != nil {
		k.seen, k.mark = nil, ""
		return sio.Still(x.Files)
	}
	if k.seen == nil || c.New || c.All {
		k.seen = sio.Still(x.Files)
	} else {
		sio.Forget(k.seen, append(c.Paths, p)...)
	}
	k.mark = c.Mark
	return k.seen
}

// AfterChange is what E7 says after a tool call changed the file p: the tests it affects with no pass kept, as
// findings (F27), and, when the project allows background runs, the line that they run once their inputs are quiet
// (CK3.3). Nothing starts here: the Background element starts the runs at a turn of the minute.
func (k *Kept) AfterChange(x sio.IO, _, p string) ([]api.Finding, string) {
	found, line, _ := k.afterChange(x, p)
	return found, line
}

// afterChange is AfterChange, with the error of a tree that go cannot list. In the middle of an edit that is no reason to speak.
func (k *Kept) afterChange(x sio.IO, p string) ([]api.Finding, string, error) {
	found, err := k.lists.AfterEdit(x, k.view(x, p), p)
	if no := (testsel.NoStart{}); errors.As(err, &no) { // the daemon knows the PATH of a session from its start only
		return nil, "warning: SE cannot say which tests the change of " + p + " affects (" + no.Error() +
			"; when go is there: start a new session, which gives SE its PATH)", nil
	}
	return found, effectiveMode(x).Line(len(found)), err
}

// EditWait is how long the answer to an edit waits for the tests that the edit affects. Go says it in tens of
// milliseconds as a rule, but its first list can take half a minute on a machine that looks at each file it opens.
const EditWait = time.Second

// Soon is AfterChange for the daemon, which lives on after the hook. An answer that is not there within EditWait does not
// hold the agent: the line says that it comes, and late gets it then, once. It is looked up anew before that, for the
// agent can have run the tests since.
func (k *Kept) Soon(x sio.IO, p string, late func(found []api.Finding, line string)) ([]api.Finding, string) {
	type said struct {
		found []api.Finding
		line  string
		err   error
	}
	look := func() (s said) {
		if broke := host.Caught(func() { s.found, s.line, s.err = k.afterChange(x, p) }); broke != nil {
			s.err = broke
		}
		return s
	}
	got := make(chan said, 1)
	go func() { got <- look() }()
	select {
	case s := <-got:
		return s.found, s.line
	case <-x.Clock.After(EditWait):
	}
	go func() {
		<-got
		s := look()
		if s.err != nil {
			s.line = "SE cannot say which tests the change of " + p + " affects (" + s.err.Error() + "); remedy: se test, which runs them"
		}
		late(s.found, s.line)
	}()
	return nil, "[SE] not checked yet: which tests the change of " + p + " affects. SE looks on, and says it with one of your next calls"
}

// effectiveMode reads the mode from settings/effective on the hub as the instance checks.
func effectiveMode(x sio.IO) Mode {
	if x.Hub != nil {
		if port, err := x.Hub.Port(sentinelname.ModuleName); err == nil {
			if v, err := port.Read(SettingsName); err == nil {
				return ReadMode(v)
			}
		}
	}
	return ReadMode(sio.Value{Name: SettingsName})
}
