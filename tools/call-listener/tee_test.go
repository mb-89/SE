// serves: F60

package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

// The sound of these tests is made here: a voice is a tone of its own that comes and goes, as words do.

// voice gives a tone of hz for the frames from to to of a recording, in both channels. words cuts it into pieces with
// silence between them.
func voice(hz float64, words bool, from, to int) []int16 {
	out := make([]int16, (to-from)*channels)
	for i := from; i < to; i++ {
		if words && i/(rate/4)%4 == 3 { // a pause of a quarter of a second after three
			continue
		}
		v := int16(8000 * math.Sin(2*math.Pi*hz*float64(i)/rate))
		out[(i-from)*channels], out[(i-from)*channels+1] = v, v
	}
	return out
}

// strength gives how much of the tone hz is in the left channel of s: 1 is the tone of voice, as it is.
func strength(s []int16, hz float64) float64 {
	var re, im float64
	n := len(s) / channels
	for i := range n {
		a := 2 * math.Pi * hz * float64(i) / rate
		re += float64(s[i*channels]) * math.Cos(a)
		im += float64(s[i*channels]) * math.Sin(a)
	}
	return 2 * math.Hypot(re, im) / float64(max(n, 1)) / 8000
}

// recording is a device that gives frames of a voice at each read, a little more or less when its clock is not ours.
type recording struct {
	hz     float64
	words  bool
	each   func(read int) int // the frames of a read
	reads  int
	at     int
	fails  int // the read that fails; 0: none
	closed bool
}

func (r *recording) read() ([]int16, error) {
	r.reads++
	if r.reads == r.fails {
		return nil, errGone
	}
	n := r.each(r.reads)
	s := voice(r.hz, r.words, r.at, r.at+n)
	r.at += n
	return s, nil
}

func (r *recording) close() { r.closed = true }

func steady(n int) func(int) int { return func(int) int { return n } }

// speaker is a device that plays a hundredth of a second at each turn, and keeps what it played.
type speaker struct {
	played []int16
	waits  int
	closed bool
}

func (s *speaker) room() (int, error) {
	s.waits = max(s.waits-rate/100, 0)
	return ahead - s.waits, nil
}

func (s *speaker) write(b []int16) error {
	s.played = append(s.played, b...)
	s.waits += len(b) / channels
	return nil
}

func (s *speaker) close() { s.closed = true }

// turns runs play for n turns.
func turns(t *testing.T, n int, near, far *part, out sink) error {
	t.Helper()
	tick, stop := make(chan time.Time), make(chan struct{})
	end := make(chan error, 1)
	go func() { end <- play(near, far, "the speaker", out, tick, stop) }()
	for range n {
		select {
		case tick <- time.Time{}:
		case err := <-end:
			return err
		}
	}
	close(stop)
	return <-end
}

// T4 (F60.a, IF8.b): the mix holds both sides of the call, each as loud as it was.
// serves: F60.a, IF8.b
func TestMixHoldsBoth(t *testing.T) {
	near, far, out := &part{name: "n", from: &recording{hz: 440, each: steady(480)}}, &part{name: "f", from: &recording{hz: 1000, each: steady(480)}}, &speaker{}
	if err := turns(t, 200, near, far, out); err != nil {
		t.Fatal(err)
	}
	s := out.played[ahead*3*channels:]
	for hz, want := range map[float64]float64{440: 1, 1000: 1, 700: 0} {
		if got := strength(s, hz); math.Abs(got-want) > 0.05 {
			t.Errorf("%.0f Hz: %.2f; want %.0f", hz, got, want)
		}
	}
}

// The range of a telephone, 300 to 3,400 Hz, comes out of the mix within 1 dB, on each side: words stay words.
// serves: IF8.a
func TestTheMixKeepsSpeech(t *testing.T) {
	for _, hz := range []float64{300, 1000, 3400} {
		for _, near := range []bool{true, false} {
			sides := []*part{{from: &recording{hz: hz, each: steady(480)}}, {from: &recording{each: steady(480)}}}
			if !near {
				sides[0], sides[1] = sides[1], sides[0]
			}
			out := &speaker{}
			if err := turns(t, 100, sides[0], sides[1], out); err != nil {
				t.Fatal(err)
			}
			if got := strength(out.played[ahead*3*channels:], hz); math.Abs(20*math.Log10(got)) > 1 {
				t.Errorf("%.0f Hz, the near side %v: %.2f of it; want 1", hz, near, got)
			}
		}
	}
}

// T4: while nobody speaks, a playback device gives nothing. Silence stands for it, and the near side runs on without a gap.
func TestLateSideIsSilence(t *testing.T) {
	far := &recording{hz: 1000, each: func(read int) int {
		if read < 100 || read >= 200 {
			return 0
		}
		return 480
	}}
	out := &speaker{}
	if err := turns(t, 300, &part{from: &recording{hz: 440, each: steady(480)}}, &part{from: far}, out); err != nil {
		t.Fatal(err)
	}
	sec := func(from, to float64) []int16 {
		return out.played[int(from*rate)*channels : int(to*rate)*channels]
	}
	for _, c := range []struct{ from, to, far float64 }{{0.3, 0.9, 0}, {1.3, 1.9, 1}, {2.3, 2.9, 0}} {
		if n, f := strength(sec(c.from, c.to), 440), strength(sec(c.from, c.to), 1000); math.Abs(n-1) > 0.05 || math.Abs(f-c.far) > 0.05 {
			t.Errorf("from %.1f s to %.1f s: near %.2f, far %.2f; want 1 and %.0f", c.from, c.to, n, f, c.far)
		}
	}
}

// Two devices have two clocks. In a call of ten minutes one of them gets a second ahead; the side stays close behind and has
// no gap and no jump.
func TestClocksDriftApart(t *testing.T) {
	for name, each := range map[string]func(int) int{
		"faster": func(read int) int { return 480 + map[bool]int{true: 8}[read%10 == 0] },
		"slower": func(read int) int { return 480 - map[bool]int{true: 8}[read%10 == 0] },
	} {
		var q queue
		most, jump, last := 0, 0, int16(0)
		r := &recording{hz: 200, each: each}
		for i := range 60_000 {
			s, _ := r.read()
			q.add(s)
			most = max(most, q.frames())
			for _, v := range q.take(480) {
				if i > 100 {
					jump = max(jump, int(math.Abs(float64(v)-float64(last))))
				}
				last = v
			}
		}
		if most > late || q.frames() < low/2 { // a tone of 200 Hz grows by at most 210 from one frame to the next
			t.Errorf("%s: at most %d frames wait, %d at the end", name, most, q.frames())
		}
		if jump > 2*210+10 {
			t.Errorf("%s: a jump of %d, which one hears", name, jump)
		}
	}
}

// What waits for longer than 200 ms goes, so the agent hears the call as it is now.
func TestLateSoundGoes(t *testing.T) {
	var q queue
	q.add(voice(440, false, 0, late))
	if q.frames() != late {
		t.Errorf("%d frames wait; want %d", q.frames(), late)
	}
	q.add(voice(440, false, 0, 1))
	if q.frames() != ahead {
		t.Errorf("after one more %d frames wait; want the newest %d", q.frames(), ahead)
	}
}

// Two loud voices at once stay on the scale.
func TestLoudVoicesStayOnTheScale(t *testing.T) {
	got := mix([]int16{32767, -32768, 32767, 20000, 100}, []int16{32767, -32768, -32768, 10000, 23})
	if got[0] < 30000 || got[1] > -30000 || got[2] != -1 || got[3] <= 24576 || got[3] >= 30000 || got[4] != 123 {
		t.Errorf("%v", got)
	}
}

// board is a device list of a laptop with a sound card, a USB headset and, with a name of a cable, that cable.
func board(more ...device) []device {
	on := func(id, name, card string, records bool) device {
		return device{id: id, name: name + " (" + card + ")", card: card, records: records}
	}
	return append([]device{
		on("mic", "Mikrofonarray", "Realtek(R) Audio", true), on("mix", "Stereomix", "Realtek(R) Audio", true), on("hmic", "Headset", "Jabra", true),
		on("digital", "Digitale Ausgabe Digital Output", "Realtek(R) Audio", false), on("speaker", "Lautsprecher", "Realtek(R) Audio", false), on("hear", "Kopfhörer", "Jabra", false),
	}, more...)
}

func vb() []device {
	const card = "VB-Audio Virtual Cable"
	return []device{{id: "cout", name: "CABLE Output (" + card + ")", card: card, records: true}, {id: "c16", name: "CABLE In 16ch (" + card + ")", card: card}, {id: "cin", name: "CABLE Input (" + card + ")", card: card}}
}

// The playback device of a route is one of the same card, and no digital output while there is another; the names are German.
func TestPairByCard(t *testing.T) {
	ds := board(vb()...)
	for rec, want := range map[string]string{"mix": "speaker", "cout": "cin"} {
		for _, d := range ds {
			if d.id == rec {
				if got, ok := pair(d, ds); !ok || got.id != want {
					t.Errorf("%s: %+v; want %s", rec, got, want)
				}
			}
		}
	}
	if _, ok := pair(device{id: "x", card: "none"}, ds); ok {
		t.Error("a card with no playback device has a pair")
	}
}

// planned gives the plan in short: mic call into, "near" when only the near side plays; or the ID of the refusal.
func planned(ds []device, w wish, mic, call string) string {
	s, err := plan(ds, w, mic, call)
	var f fault
	if errors.As(err, &f) {
		return f.id
	}
	out := s.mic.id + " " + s.call.id + " " + s.into.id
	if s.nearOnly {
		out += " near"
	}
	return out
}

// cableOf gives a virtual cable of its own: both devices, named with the letter.
func cableOf(letter string, plays state) []device {
	card := "VB-Audio Cable " + letter
	return []device{{id: "out" + letter, name: "CABLE-" + letter + " Output (" + card + ")", card: card, records: true},
		{id: "in" + letter, name: "CABLE-" + letter + " Input (" + card + ")", card: card, state: plays}}
}

// Of two virtual cables the one that --into names is the way: start names its recording device, and refuses it as the
// microphone, for it would hear itself without end. No other cable, and no Stereo Mix, takes its place.
func TestTwoCables(t *testing.T) {
	ds := board(append(cableOf("A", isOn), cableOf("B", isOn)...)...)
	s, err := plan(ds, wish{into: "CABLE-B"}, "hmic", "hear")
	if err != nil || s.into.id != "inB" || s.records != "\"CABLE-B Output (VB-Audio Cable B)\"" {
		t.Errorf("the second cable: %+v %v", s, err)
	}
	for _, c := range []struct{ mic, into, want string }{{"CABLE-B", "CABLE-B", errLoop}, {"CABLE-A", "CABLE-A", errLoop}, {"CABLE-A", "CABLE-B", "outA hear inB"}} {
		if got := planned(ds, wish{mic: c.mic, into: c.into}, "hmic", "hear"); got != c.want {
			t.Errorf("--mic %s --into %s: %s; want %s", c.mic, c.into, got, c.want)
		}
	}
	if s, err := plan(ds, wish{into: "Lautsprecher"}, "hmic", "hear"); err != nil || !strings.Contains(s.records, "Stereomix") {
		t.Errorf("the card of Stereo Mix beside a cable: %+v %v", s, err)
	}
	off := cableOf("B", isOn)
	off[0].state = switchedOff
	_, err = plan(board(off...), wish{into: "CABLE-B"}, "hmic", "hear")
	if err == nil || !strings.Contains(err.Error(), `"CABLE-B Output (VB-Audio Cable B)", the other end of the cable, is not on. Remedy: `) {
		t.Errorf("a cable whose recording device is off: %v", err)
	}
	const card = "Virtual Audio Cable" // a driver that gives its cables one card, and both ends one name
	var lines []device
	for _, n := range []string{"Line 1", "Line 2"} {
		lines = append(lines, device{id: "rec " + n, name: n + " (" + card + ")", card: card, records: true}, device{id: "play " + n, name: n + " (" + card + ")", card: card})
	}
	if s, err := plan(board(lines...), wish{into: "Line 2"}, "hmic", "hear"); err != nil || s.records != "\"Line 2 (Virtual Audio Cable)\"" {
		t.Errorf("two cables of one card: %+v %v", s, err)
	}
	if got := planned(board(lines...), wish{into: "Line 2", mic: "Line 2"}, "hmic", "hear"); got != errLoop {
		t.Errorf("both ends of the second line: %s", got)
	}
}

// start takes a way that is ready: a cable without its playback device gives way to one that is whole, or to Stereo Mix.
func TestAHalfCableIsNoWay(t *testing.T) {
	half := cableOf("A", switchedOff)
	for name, c := range map[string]struct {
		ds   []device
		want string
	}{
		"beside a whole one": {append(slices.Clone(half), board(cableOf("B", isOn)...)...), "hmic hear inB"},
		"beside Stereo Mix":  {append(slices.Clone(half), board()...), "hmic hear speaker"},
		"with no other way":  {append(slices.Clone(half), device{id: "m", name: "m", records: true}, device{id: "s", name: "s"}), errNoRoute},
	} {
		mic, call := "hmic", "hear"
		if c.want == errNoRoute {
			mic, call = "m", "s"
		}
		if got := planned(c.ds, wish{}, mic, call); got != c.want {
			t.Errorf("%s: %s; want %s", name, got, c.want)
		}
	}
	if _, err := plan(append(half, device{id: "m", name: "m", records: true}, device{id: "s", name: "s"}), wish{}, "m", "s"); err == nil || !strings.Contains(err.Error(), "Remedy: run se tool call-listener check") {
		t.Errorf("the remedy: %v", err)
	}
}

// When the call plays on the card of Stereo Mix, your voice goes to the device of the call: headphones there, and not the
// speaker beside the microphone. On a speaker the others hear an echo, and start says so.
func TestYourVoiceStaysInTheHeadphones(t *testing.T) {
	ds := board(device{id: "phones", name: "Kopfhörer (Realtek(R) Audio)", card: "Realtek(R) Audio"})
	if got := planned(ds, wish{}, "mic", "phones"); got != "mic phones phones near" {
		t.Errorf("the headphones of the card: %s", got)
	}
	s, _ := plan(ds, wish{}, "mic", "speaker")
	if say := strings.Join(s.say, " "); !strings.Contains(say, "you will hear your own voice") || !strings.Contains(say, "the others hear an echo") {
		t.Errorf("start says: %q", say)
	}
}

// The choice of the devices: a cable before Stereo Mix, because it makes no sound; the ones that Windows uses for calls; and
// the names that the person gives.
func TestPlan(t *testing.T) {
	cabled := board(vb()...)
	for _, c := range []struct {
		name      string
		ds        []device
		w         wish
		mic, call string
		want      string
	}{
		{"a cable before Stereo Mix", cabled, wish{}, "hmic", "hear", "hmic hear cin"},
		{"Stereo Mix, the call on a headset", board(), wish{}, "hmic", "hear", "hmic hear speaker"},
		{"Stereo Mix, the call on its own card", board(), wish{}, "mic", "speaker", "mic speaker speaker near"},
		{"names", cabled, wish{mic: "mikrofon", call: "lautsprecher"}, "hmic", "hear", "mic speaker cin"},
		{"a loop cable", board(), wish{into: "Digital Output"}, "hmic", "hear", "hmic hear digital"},
		{"the microphone is the cable", cabled, wish{}, "cout", "hear", errLoop},
		{"the call plays into the cable", cabled, wish{}, "hmic", "cin", errLoop},
		{"no route", []device{{id: "m", name: "m", records: true}, {id: "s", name: "s"}}, wish{}, "m", "s", errNoRoute},
		{"an unknown name", cabled, wish{mic: "nobody"}, "hmic", "hear", errDevice},
		{"a name of two", cabled, wish{call: "realtek"}, "hmic", "hear", errDevice},
		{"no microphone", []device{{id: "s", name: "s"}}, wish{}, "", "s", errDevice},
		{"Windows names none", cabled, wish{}, "", "hear", errDevice},
	} {
		if got := planned(c.ds, c.w, c.mic, c.call); got != c.want {
			t.Errorf("%s: %s; want %s", c.name, got, c.want)
		}
	}
	s, _ := plan(board(), wish{into: "digital"}, "hmic", "hear") // a digital output of the card of Stereo Mix
	if !strings.Contains(s.records, "Stereomix") {
		t.Errorf("Stereo Mix records its whole card: %q", s.records)
	}
}

// Each error of a device says what helps.
func TestRefusalsOfADevice(t *testing.T) {
	for err, want := range map[error]string{errBlocked: "Privacy & security", errHeld: "exclusive mode", errGone: "went away", errors.New("0x1"): "does not work: 0x1"} {
		got := refusal("Mic", fmt.Errorf("x: %w", err))
		if err.Error() == "0x1" {
			got = refusal("Mic", err)
		}
		if !strings.Contains(got.Error(), want) || !strings.Contains(got.Error(), "\"Mic\"") {
			t.Errorf("%v: %v", err, got)
		}
	}
}

// echoes is a microphone beside the speaker of the computer: it hears the voice of the person, and gain times what the tool
// played a while ago. It clips as a real one does.
type echoes struct {
	person func(from, to int) []int16
	gain   float64
	played []int16 // what the tool wrote, from a delay on
	at     int
}

// after is how long the sound takes from the speaker back through the microphone: 80 ms.
const after = 80 * rate / 1000

func (e *echoes) read() ([]int16, error) {
	out := e.person(e.at, e.at+480)
	e.at += 480
	for i := range out {
		v := float64(out[i])
		if i < len(e.played) {
			v += e.gain * float64(e.played[i])
		}
		out[i] = int16(max(min(v, math.MaxInt16), math.MinInt16))
	}
	e.played = e.played[min(len(out), len(e.played)):]
	return out, nil
}
func (e *echoes) close()                {}
func (e *echoes) room() (int, error)    { return 480, nil }
func (e *echoes) write(b []int16) error { e.played = append(e.played, b...); return nil }

func said(hz, loud float64, words bool) func(from, to int) []int16 {
	return func(from, to int) []int16 {
		s := voice(hz, words, from, to)
		for i := range s {
			s[i] = int16(max(min(loud*float64(s[i]), math.MaxInt16), math.MinInt16))
		}
		return s
	}
}

// F60.a: with Stereo Mix the speaker of the computer can come back into the microphone. When it comes back louder each time,
// the tool stops by itself. A call that is only loud goes on.
func TestAnEchoWithoutEndStops(t *testing.T) {
	quiet := func(from, to int) []int16 { return make([]int16, (to-from)*channels) }
	short := func(from, to int) []int16 { // one word, then nothing: only the echo is left
		if from < rate/2 {
			return said(440, 1, false)(from, to)
		}
		return quiet(from, to)
	}
	for _, c := range []struct {
		what   string
		person func(from, to int) []int16
		gain   float64
		far    source
		aloud  bool // the tool plays on a speaker; else into a virtual cable, which nobody hears
		stops  bool
	}{
		{"it comes back louder", short, 1.3, nil, true, true},
		{"it comes back louder, with a voice of the others", short, 1.3, &recording{hz: 700, words: true, each: steady(480)}, true, true},
		{"it comes back quieter", short, 0.7, nil, true, false},
		{"a virtual cable plays nothing aloud", said(440, 8, false), 0, nil, false, false},
		{"the person shouts, in words", said(440, 4, true), 0, nil, true, false},
		{"the microphone is much too loud, and the person speaks without a pause", syllables, 0, nil, true, false},
		{"loud music of the others, and nobody speaks", quiet, 0, loudly{&recording{hz: 700, each: steady(480)}}, true, false},
	} {
		e := &echoes{person: c.person, gain: c.gain, played: make([]int16, after*channels)}
		err := turns(t, 3000, &part{name: "Mikrofon", from: e, aloud: c.aloud}, &part{name: "Headset", from: c.far}, e) // 30 seconds
		if errors.Is(err, errEcho) != c.stops || !c.stops && err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
	}
}

// syllables is a voice far above the scale, with 4.5 syllables a second, 60 ms of quiet between two, and no other pause.
func syllables(from, to int) []int16 {
	out := said(440, 1, false)(from, to)
	for i := range out {
		if (from+i/channels)%(rate*2/9) < rate*6/100 {
			out[i] = 0
		}
		out[i] = int16(max(min(40*int(out[i]), math.MaxInt16), math.MinInt16))
	}
	return out
}

// The limit is 5 seconds above three quarters of the scale, and one quiet moment starts it anew.
func TestTheLimitOfAnEcho(t *testing.T) {
	loud := func(level int16, ms int) []int16 {
		out := make([]int16, rate/1000*ms*channels)
		for i := range out {
			out[i] = level
		}
		return out
	}
	heard := func(blocks ...[]int16) bool {
		var h howl
		over := false
		for _, b := range blocks {
			for len(b) > 0 {
				n := min(len(b), 480*channels)
				over = h.hears(b[:n]) || over
				b = b[n:]
			}
		}
		return over
	}
	for what, c := range map[string]struct{ got, want bool }{
		"4.9 seconds":                {heard(loud(knee+1, 4900)), false},
		"5 seconds":                  {heard(loud(knee+1, 5000)), true},
		"5 seconds, below the scale": {heard(loud(-knee-1, 5000)), true},
		"three quarters":             {heard(loud(knee, 9000)), false},
		"a quiet moment":             {heard(loud(knee+1, 4900), loud(0, 40), loud(knee+1, 4900)), false},
	} {
		if c.got != c.want {
			t.Errorf("%s: %v", what, c.got)
		}
	}
}

// loudly is a recording at the limit of the scale.
type loudly struct{ source }

func (l loudly) read() ([]int16, error) {
	s, err := l.source.read()
	for i := range s {
		s[i] = int16(max(min(4*int(s[i]), math.MaxInt16), math.MinInt16))
	}
	return s, err
}
