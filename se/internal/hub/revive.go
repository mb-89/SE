package hub

import (
	"time"

	sio "se/internal/io"
)

// Reviver starts the hub again after a crash, in the module host that the hub left. With only hooks open nothing else would, and each
// call would pass with no check. A hub that crashes again and again costs three starts a minute at most (AgainEnv). Then the Reviver
// waits until it may try again, as long as a session is open that needs a hub.
type Reviver struct {
	Machine Machine
	Clock   sio.Clock
	Env     []string
	// Start starts the hub; alone: another hub stands and has the door, so the new one tells it what was open, and ends.
	Start func(env []string, alone bool) error
	// Away answers the hooks while no hub is there, until back is called.
	Away func() (back func())
	// Removed says that SE is not on the machine any more.
	Removed func() bool
}

// crashed is why a hub starts again after a crash. It begins with crashedWord.
const (
	crashedWord = "it crashed"
	crashed     = crashedWord + "; its values are derived again"
)

// reviveLook is the pause between two looks while the Reviver waits. It is short: a hub that a command starts meanwhile wants the port
// of the door, and takes another one when it does not get it soon.
const reviveLook = time.Second

// Run starts the hub, or waits until it may. stand is what the last hub had open (Left).
func (r Reviver) Run(stand []byte) {
	left, from := LeftOf(stand, nil), r.Clock.Now()
	if r.again(crashed) {
		return
	}
	back := r.Away()
	for removed := 0; removed < 2 && left.needed(r.Clock.Now()); {
		<-r.Clock.After(reviveLook)
		if r.stands() {
			back()
			_ = r.Start(append(r.Env, WhyEnv+"="+r.since(from)), true)
			return
		}
		if removed++; !r.Removed() {
			removed = 0
		}
		if _, may := AgainEnv(r.Env, crashed, r.Clock.Now()); removed > 0 || !may {
			continue
		}
		if back(); r.again(r.since(from)) {
			return
		}
		back = r.Away()
	}
	back()
}

// again starts the hub, when it may start now. A start that fails counts too.
func (r *Reviver) again(why string) bool {
	env, may := AgainEnv(r.Env, why, r.Clock.Now())
	r.Env = env
	return may && r.Start(env, false) == nil
}

// since is crashed for a hub that was away since from: the person reads for how long no call was checked.
func (r *Reviver) since(from time.Time) string {
	return crashed + "; no call was checked for " + r.Clock.Now().Sub(from).Round(time.Second).String()
}

// stands says whether a hub answers.
func (r *Reviver) stands() bool {
	st, err := r.Machine.Standing()
	c, err := dialIf(r.Machine, st, err, st.Admin)
	if err == nil {
		c.Close()
	}
	return err == nil
}

// needed says whether a session of k can still be open at now. Sessions that nobody knows count.
func (k *Left) needed(now time.Time) bool {
	if k.Sessions == nil {
		return true
	}
	s := sessions{}
	s.take(k.Sessions)
	return s.live(now)
}
