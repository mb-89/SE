package hub

// The handover (HUB1.10): a daemon that ends while somebody needs a hub (HandsOver says when) leaves its values
// and its open sessions to the daemon that takes its place. They go from memory to memory and are never stored: a hub
// that is off still starts at the defaults (DEC-U73).
//
// The seed of the bucket comes over too, so the new daemon treats the values as those of any other build (seed): its
// defaults win over the values when they changed; with the same defaults the values stay, and each read checks a value
// that other contracts wrote.

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrStuck is the end of a daemon with a part that is stuck: Go cannot end a goroutine, so the daemon ends, and a
// new one starts in its place.
var ErrStuck = errors.New("a part of the hub is stuck: the hub starts again")

// ErrWoken is the end of an idle daemon that a session of the harness reached while it ended.
var ErrWoken = errors.New("a session opened while the idle hub ended: the hub starts again")

// HandsOver says whether a daemon that ended with err leaves its place to another one.
func HandsOver(err error) bool {
	return errors.Is(err, ErrReplaced) || errors.Is(err, ErrStuck) || errors.Is(err, ErrWoken)
}

// Left is what a daemon leaves to the next one.
type Left struct {
	Handed   bool                         `json:"handed"`   // a daemon left this and holds the start claim
	Values   map[string]map[string][]byte `json:"values"`   // workspace -> the entries of its bucket
	Sessions map[string]time.Time         `json:"sessions"` // the open ones; nil: nobody knows them
	// Open are the top folders of the open workspaces. The next daemon opens them, so that their writers write their
	// values again: with no hook and no command nobody else would.
	Open []string `json:"open"`
}

// The variables of a hub that starts again by itself.
const (
	// WhyEnv says why; the hub tells it as a finding.
	WhyEnv = "SE_HUB_WHY"
	// againEnv holds the last starts of this kind, each as "<Unix seconds>:<part>": the part that was stuck, "" for a crash.
	againEnv = "SE_HUB_AGAIN"
)

// AgainEnv gives the environment of a hub that starts again by itself at now because of why. false: it did so three
// times within a minute, so another start would not help.
func AgainEnv(env []string, why string, now time.Time) ([]string, bool) {
	return againIn(env, "", why, now, faultWindow)
}

// StuckEnv is AgainEnv for a hub that ended with err, a stuck part. A part takes longer than its limit before it counts as
// stuck, so three times do not fall in a minute: here the starts of againAfter count, or of a minute for a part with a short limit (againWithin). Each part has its own count: slow work
// of one does not cost the guard its new start.
func StuckEnv(env []string, err error, now time.Time) ([]string, bool) {
	var s stuck
	errors.As(err, &s)
	return againIn(env, s.part, err.Error(), now, cmp.Or(s.again, againAfter))
}

func againIn(env []string, part, why string, now time.Time, within time.Duration) ([]string, bool) {
	var past []string
	n := 0
	out := slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		if v, ok := strings.CutPrefix(kv, againEnv+"="); ok {
			for _, at := range strings.Split(v, ",") {
				start, of, _ := strings.Cut(at, ":")
				sec, err := strconv.ParseInt(start, 10, 64)
				age := now.Sub(time.Unix(sec, 0))
				if err != nil || age <= -faultWindow || age >= againAfter || of == part && age >= within {
					continue
				}
				if past = append(past, at); of == part {
					n++
				}
			}
			return true
		}
		return strings.HasPrefix(kv, WhyEnv+"=")
	})
	if n >= maxFaults {
		return env, false
	}
	past = append(past, strconv.FormatInt(now.Unix(), 10)+":"+part)
	return append(out, WhyEnv+"="+why, againEnv+"="+strings.Join(past, ",")), true
}

// LeftEnv gives a hub what the last one had open when it gets no input: when it was so slow to start that it was started
// again (programs.Process.Successor). The values do not fit in a variable: their writers make them again.
const LeftEnv = "SE_HUB_LEFT"

// maxVar is the longest variable that each system starts a program with.
const maxVar = 32000

// InEnv gives env with what k has open, as far as it fits: the folders go first, for the next hook opens each again.
func (k Left) InEnv(env []string) []string {
	k.Values = nil
	b := mustJSON(k)
	for _, cut := range []func(){func() { k.Open = nil }, func() { k.Sessions = nil }} {
		if len(b) > maxVar {
			cut()
			b = mustJSON(k)
		}
	}
	return append(slices.Clone(env), LeftEnv+"="+string(b))
}

// LeftOf reads what the last hub left: in the program's input, or in the variable LeftEnv.
func LeftOf(input []byte, env map[string]string) *Left {
	for _, b := range [][]byte{input, []byte(env[LeftEnv])} {
		k := &Left{}
		if json.Unmarshal(b, k) == nil { // a part of it counts as nothing
			return k
		}
	}
	return &Left{}
}

// crashSubject takes, in the admin account, what the hub before this one had.
const crashSubject = "hub.crashed"

// crash is the word about the hub before the one that stands. Why says how it crashed or what was stuck in it; "" after
// any other handover.
type crash struct {
	Why string `json:"why"`
	Left
}

// tell gives k to the hub that stands: another one started it, and it knows nothing. The standing file may be the one
// of the hub before for a moment more. The values go first, each workspace by itself: one that is too big for a message
// is lost alone.
func (r Real) tell(k crash) {
	for end := r.Clock.Now().Add(claimStale); r.Clock.Now().Before(end); r.Clock.Sleep(10 * poll) {
		st, err := r.Standing()
		if err != nil {
			continue
		}
		c, err := r.Dial(st.URL, st.Admin)
		if err != nil {
			continue
		}
		for ws, es := range k.Values {
			_, _ = c.Request(crashSubject, mustJSON(crash{Left: Left{Values: map[string]map[string][]byte{ws: es}}}), leaveWait)
		}
		k.Values = nil
		_, err = c.Request(crashSubject, mustJSON(k), leaveWait)
		c.Close()
		if err == nil {
			return
		}
	}
}

// putAll writes the entries into the bucket bk, the seed last: a bucket that got only a part of them has no seed, and
// the first bus fills it with the defaults.
func putAll(bk Bucket, entries map[string][]byte) error {
	for k, v := range entries {
		if k == seedKey {
			continue
		}
		if _, err := bk.Put(k, v); err != nil {
			return err
		}
	}
	if s, ok := entries[seedKey]; ok {
		_, err := bk.Put(seedKey, s)
		return err
	}
	return nil
}

// leave gives what the daemon leaves to the next one: the values of each workspace in wss, and the open sessions.
func leave(wss []string, open func(ws string) (Conn, error), stand Left) Left {
	k := stand
	k.Handed, k.Values = true, map[string]map[string][]byte{}
	for _, ws := range wss {
		c, err := open(ws)
		if err != nil {
			continue // this workspace starts at the defaults, as after a crash
		}
		if bk, err := c.Bucket(BucketName(ws), Memory); err == nil {
			if es, err := bk.All(); err == nil {
				k.Values[ws] = es
			}
		}
		c.Close()
	}
	return k
}

// take writes the values that the last daemon left into the buckets of this one that nobody has opened yet.
func (k Left) take(open func(ws string) (Conn, error)) {
	for ws, es := range k.Values {
		c, err := open(ws)
		if err != nil {
			continue
		}
		if bk, err := c.Bucket(BucketName(ws), Memory); err == nil {
			if _, _, err := bk.Get(seedKey); errors.Is(err, ErrNoKey) {
				_ = putAll(bk, es)
			}
		}
		c.Close()
	}
}
