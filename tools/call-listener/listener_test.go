// serves: F60

package main

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/build"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fake is a computer in memory: its audio, and the place where two calls of the tool meet.
type fake struct {
	ds        []device
	mic, call string // the devices for calls, by id
	err       error
	refuses   map[string]error // a device that does not open, by id
	muted     string           // the id of a device that is muted
	closed    int
	heard     map[string]*recording
	out       *speaker

	mu    sync.Mutex
	text  string
	stop  chan struct{}
	stuck bool // the one that runs does not end
}

func (f *fake) devices() ([]device, error) { return f.ds, f.err }
func (f *fake) close()                     { f.closed++ }
func (f *fake) usual() (string, string)    { return f.mic, f.call }
func (f *fake) silent(d device) bool       { return d.id == f.muted }

func (f *fake) record(d device) (source, error) {
	if err := f.refuses[d.id]; err != nil {
		return nil, err
	}
	if f.heard == nil {
		f.heard = map[string]*recording{}
	}
	f.heard[d.id] = &recording{hz: map[bool]float64{true: 440, false: 1000}[d.records], words: true, each: steady(480)}
	return f.heard[d.id], nil
}

func (f *fake) play(d device) (sink, error) {
	if err := f.refuses[d.id]; err != nil {
		return nil, err
	}
	f.out = &speaker{}
	return f.out, nil
}

func (f *fake) enter(text string) (<-chan struct{}, func(), bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stop != nil {
		return nil, nil, false, nil
	}
	f.text, f.stop = text, make(chan struct{})
	return f.stop, func() { f.mu.Lock(); f.stop = nil; f.mu.Unlock() }, true, nil
}

func (f *fake) look() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.text, f.stop != nil
}

func (f *fake) end(time.Duration) bool {
	if f.stuck {
		return false
	}
	f.mu.Lock()
	close(f.stop)
	f.mu.Unlock()
	for _, runs := f.look(); runs; _, runs = f.look() {
		runtime.Gosched()
	}
	return true
}

// machine gives the computer to run, with a turn whenever the tool waits for one.
func (f *fake) machine() machine {
	return machine{goos: "windows", open: func() (sound, error) { return f, nil }, station: f, breaks: make(chan struct{}),
		ticks: func() (<-chan time.Time, func()) {
			tick, end := make(chan time.Time), make(chan struct{})
			go func() {
				for {
					select {
					case tick <- time.Time{}:
					case <-end:
						return
					}
				}
			}()
			return tick, func() { close(end) }
		}}
}

// call runs the tool on the computer s.
func call(s *fake, args ...string) (code int, stdout, stderr string) {
	var out, errs strings.Builder
	code = run(s.machine(), args, &out, &errs)
	return code, out.String(), errs.String()
}

// T1 (F62.d): on another system each word gives the one line and exit 2, and the devices are never read.
func TestOtherSystemSaysWindowsOnly(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		for _, args := range [][]string{nil, {"check"}, {"start"}, {"stop"}, {"nothing"}} {
			var out, errs strings.Builder
			code := run(machine{goos: goos, open: func() (sound, error) { t.Error("the devices are read"); return nil, nil }}, args, &out, &errs)
			want := "call-listener: error call-listener.unsupported-system: the call listener runs on Windows only, and this system is " + goos +
				"; it records the Windows audio devices. Remedy: run it on a Windows computer.\n"
			if code != 2 || out.String() != "" || errs.String() != want {
				t.Errorf("%s %v: %d %q %q", goos, args, code, out.String(), errs.String())
			}
		}
	}
}

// cardOf gives the card in the name of a device: "Realtek(R) Audio" of "Stereo Mix (Realtek(R) Audio)".
func cardOf(name string) string {
	_, card, _ := strings.Cut(strings.TrimSuffix(name, ")"), "(")
	return card
}

func in(name string, s state) device {
	return device{id: name, name: name, card: cardOf(name), records: true, state: s}
}

func out(name string, s state) device {
	return device{id: name, name: name, card: cardOf(name), state: s}
}

// T2 (F60.b): the check names each route and what to do for it; exit 0 when one is ready, else 1. Windows translates the
// names, and a playback device is no route.
func TestCheckNamesRoutes(t *testing.T) {
	mic, speaker := in("Microphone (Realtek(R) Audio)", isOn), out("Speakers (Realtek(R) Audio)", isOn)
	for name, c := range map[string]struct {
		ds   []device
		code int
		says []string
	}{
		"Stereo Mix is on":     {[]device{mic, speaker, in("Stereo Mix (Realtek(R) Audio)", isOn)}, 0, []string{"Stereo Mix, a recording device of many sound cards: ready (Stereo Mix (Realtek(R) Audio))"}},
		"it is off":            {[]device{mic, speaker, in("Stereo Mix (Realtek(R) Audio)", switchedOff)}, 1, []string{"switched off (Stereo Mix (Realtek(R) Audio)); switch it on", "Show Disabled Devices"}},
		"in German":            {[]device{in("Stereomix (Realtek(R) Audio)", isOn), out("Lautsprecher (Realtek(R) Audio)", isOn)}, 0, []string{"ready (Stereomix (Realtek(R) Audio))"}},
		"two of them":          {[]device{in("Stereo Mix (A)", switchedOff), in("Stereo Mix (B)", isOn), in("Stereo Mix (C)", switchedOff), out("Speakers (B)", isOn)}, 0, []string{"ready (Stereo Mix (B))"}},
		"a virtual cable":      {[]device{mic, in("CABLE Output (VB-Audio Virtual Cable)", isOn), out("CABLE Input (VB-Audio Virtual Cable)", isOn)}, 0, []string{"Virtual cable, a driver with a recording device and a playback device: ready (CABLE Output", "Stereo Mix, a recording device of many sound cards: not on this computer"}},
		"it is not plugged in": {[]device{in("Voicemeeter Out B1", unplugged)}, 1, []string{"not plugged in (Voicemeeter Out B1)"}},
		"only its playback":    {[]device{out("CABLE Input (VB-Audio Virtual Cable)", isOn)}, 1, []string{"Virtual cable, a driver with a recording device and a playback device: not on this computer; your IT can install one"}},
		// start needs both devices of the way: a playback device that is missing, off, of another card, or not plugged in
		"no speaker":    {[]device{mic, in("Stereo Mix (Realtek(R) Audio)", isOn), out("Headphones (Jabra)", isOn)}, 1, []string{`not ready: "Stereo Mix (Realtek(R) Audio)" is on, and Windows shows no playback device of its card; `}},
		"half a cable":  {[]device{mic, in("CABLE Output (VB-Audio Virtual Cable)", isOn)}, 1, []string{`not ready: "CABLE Output (VB-Audio Virtual Cable)" is on, and Windows shows no playback device of its card; install its driver again`}},
		"it plays not":  {[]device{in("CABLE Output (VB-Audio Virtual Cable)", isOn), out("CABLE Input (VB-Audio Virtual Cable)", switchedOff)}, 1, []string{`not ready: its playback device "CABLE Input (VB-Audio Virtual Cable)" is switched off; switch it on in the sound settings, on the page Playback`}},
		"an empty jack": {[]device{in("Stereo Mix (Realtek(R) Audio)", isOn), out("Speakers (Realtek(R) Audio)", unplugged)}, 1, []string{`not ready: its playback device "Speakers (Realtek(R) Audio)" is not plugged in; plug a headphone or a speaker in there`}},
		"the whole one": {[]device{in("CABLE-A Output (VB-Audio Cable A)", isOn), in("CABLE-B Output (VB-Audio Cable B)", isOn), out("CABLE-B Input (VB-Audio Cable B)", isOn)}, 0, []string{"ready (CABLE-B Output (VB-Audio Cable B))"}},
		"in Polish": {[]device{in("Miks stereo (Realtek(R) Audio)", isOn), speaker}, 1, []string{"not on this computer under a name that SE knows (English, German, French, Spanish and Italian)",
			`the recording devices here are "Miks stereo (Realtek(R) Audio)"; if one of them is Stereo Mix, SE cannot use it under this name: use a virtual cable`}},
		"nothing": {nil, 1, []string{"this sound card offers none", "Loop cable"}},
	} {
		s := &fake{ds: c.ds}
		code, out, errs := call(s, "check")
		if code != c.code || errs != "" || s.closed != 1 || !strings.HasSuffix(out, "\n"+reminder+"\n") || strings.Count(out, "\n") != 4 {
			t.Errorf("%s: %d %q %q, closed %d times", name, code, out, errs, s.closed)
		}
		for _, w := range c.says {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in\n%s", name, w, out)
			}
		}
	}
}

// T5 to T7: what cannot be done is one line on the error stream, and exit 2.
func TestErrors(t *testing.T) {
	for _, c := range []struct {
		s    *fake
		args []string
		want string
	}{
		{&fake{}, nil, "call-listener.unknown-word: no word is given. Remedy: use start, stop, status, check, map or tasks;"},
		{&fake{}, []string{"chekc"}, `call-listener.unknown-word: "chekc" is no word of the call listener. Remedy: use start, stop, status, check, map or tasks;`},
		{&fake{}, []string{"check", "now"}, `call-listener.unknown-word: check does not take "now"`},
		{&fake{}, []string{"start", "--mic"}, `call-listener.unknown-word: start does not take "--mic"`},
		{&fake{}, []string{"start", "--mic=a", "--loud=b"}, `call-listener.unknown-word: start does not take "--loud=b"`},
		{&fake{ds: board(), mic: "hmic", call: "hear", refuses: map[string]error{"hmic": errBlocked}}, []string{"start"}, `call-listener.device-refused: Windows does not let programs use "Headset (Jabra)". Remedy: Settings, Privacy`},
		{&fake{ds: board(), mic: "hmic", call: "hear", refuses: map[string]error{"hear": errHeld}}, []string{"start"}, "call-listener.device-refused: another program has"},
		{&fake{ds: board(), mic: "hmic", call: "hear", refuses: map[string]error{"speaker": errGone}}, []string{"start"}, "call-listener.device-lost: "},
		{&fake{stop: make(chan struct{}), text: "it hears x"}, []string{"start"}, "call-listener.runs: the call listener runs already: it hears x. Remedy: run se tool call-listener stop"},
		{&fake{stop: make(chan struct{}), stuck: true}, []string{"stop"}, "call-listener.does-not-stop: "},
		{&fake{err: errors.New("no service\nmore")}, []string{"check"}, "call-listener.list-failed: the audio devices cannot be listed: no service. Remedy: "},
	} {
		code, out, errs := call(c.s, c.args...)
		if code != 2 || out != "" || !strings.HasPrefix(errs, "call-listener: error "+c.want) || strings.Count(errs, "\n") != 1 {
			t.Errorf("%v: %d %q %q; want %q", c.args, code, out, errs, c.want)
		}
	}
}

// T1 without Windows (F60.a, F60.c): start names the device to select, plays both sides into it until stop, and closes each
// stream. status tells of it, and a second start is refused.
func TestACall(t *testing.T) {
	s := &fake{ds: board(vb()...), mic: "hmic", call: "hear", muted: "cout"}
	var out, errs strings.Builder
	end := make(chan int)
	go func() { end <- run(s.machine(), []string{"start"}, &out, &errs) }()
	for _, runs := s.look(); !runs; _, runs = s.look() {
		runtime.Gosched()
	}
	if code, said, _ := call(s, "status"); code != 0 || said != "running: it hears \"Headset (Jabra)\" and what \"Kopfhörer (Jabra)\" plays; the dictation app records \"CABLE Output (VB-Audio Virtual Cable)\"\n" {
		t.Errorf("status: %d %q", code, said)
	}
	if code, _, said := call(s, "start"); code != 2 || !strings.Contains(said, "call-listener.runs") {
		t.Errorf("a second start: %d %q", code, said)
	}
	time.Sleep(50 * time.Millisecond) // some turns
	if code, said, _ := call(s, "stop"); code != 0 || !strings.HasPrefix(said, "stopped; every audio default and level is as before") {
		t.Errorf("stop: %d %q", code, said)
	}
	if code := <-end; code != 0 || errs.String() != "" {
		t.Fatalf("start: %d %q", code, errs.String())
	}
	want := "Select \"CABLE Output (VB-Audio Virtual Cable)\" as the microphone in your dictation app.\n" +
		"It hears you at \"Headset (Jabra)\" and the others at \"Kopfhörer (Jabra)\".\n" +
		"\"CABLE Output (VB-Audio Virtual Cable)\" is muted or at zero, so nothing arrives: sound settings, Recording, its properties, Levels.\n" +
		"It runs until you press Ctrl+C or run se tool call-listener stop.\n" + reminder + "\nstopped\n"
	if out.String() != want {
		t.Errorf("start says\n%s\nwant\n%s", out.String(), want)
	}
	if s.closed != 1 || !s.out.closed || len(s.heard) != 2 || !s.heard["hmic"].closed || !s.heard["hear"].closed {
		t.Errorf("not every device is closed: %+v", s)
	}
	if n, f := strength(s.out.played, 440), strength(s.out.played, 1000); n < 0.3 || f < 0.3 {
		t.Errorf("the device got near %.2f and far %.2f", n, f)
	}
	for word, want := range map[string]string{"stop": "not running\n", "status": "stopped\n"} {
		if code, said, _ := call(s, word); code != 0 || said != want {
			t.Errorf("%s with none: %d %q", word, code, said)
		}
	}
}

// With Stereo Mix, start says how to keep the speaker silent; when the call plays on the same card, only the near side is
// played, for the others are in the recording device already. A device that goes away ends the tool with its name.
func TestStereoMixAndALostDevice(t *testing.T) {
	for call, want := range map[string]string{"hear": "\"Lautsprecher (Realtek(R) Audio)\" plays the call aloud, with your own voice. A microphone beside it hears both again, and that echoes without end: plug something", "speaker": "you will hear your own voice"} {
		s := &fake{ds: board(), mic: "hmic", call: call}
		m := s.machine()
		breaks := make(chan struct{})
		m.breaks = breaks
		close(breaks) // Ctrl+C
		var out, errs strings.Builder
		if code := run(m, []string{"start"}, &out, &errs); code != 0 || !strings.Contains(out.String(), want) || !strings.Contains(out.String(), "Select \"Stereomix") {
			t.Errorf("%s: %d %q %q", call, code, out.String(), errs.String())
		}
		if _, both := s.heard[call]; both != (call == "hear") {
			t.Errorf("the call on %s: its device is recorded: %v", call, both)
		}
	}
	near := &part{name: "Headset", from: &recording{hz: 1, each: steady(480), fails: 3}}
	var l lost
	if err := turns(t, 10, near, &part{}, &speaker{}); !errors.As(err, &l) || l.device != "Headset" || !errors.Is(l.err, errGone) {
		t.Errorf("the lost device: %v", err)
	}
}

// code gives the Go files of the tool without its tests, by name.
func code(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		out[p] = string(b)
		return err
	})
	if err != nil || len(out) == 0 {
		t.Fatalf("the source: %v", err)
	}
	return out
}

// T9 (F60.e): each task of the editor runs a word that the tool knows, with no shell between them; the one that runs through
// the call is a background task, so it does not hold the editor.
func TestEditorTasksRunToolWords(t *testing.T) {
	var out, errs strings.Builder
	if code := run(machine{goos: "linux"}, []string{"tasks"}, &out, &errs); code != 0 || errs.String() != "" {
		t.Fatalf("tasks: %d %q", code, errs.String())
	}
	var f struct {
		Version string
		Tasks   []struct {
			Label, Type, Command string
			Args                 []string
			IsBackground         bool
		}
	}
	if err := json.Unmarshal([]byte(out.String()), &f); err != nil || f.Version != "2.0.0" {
		t.Fatalf("the tasks: %v, version %q", err, f.Version)
	}
	var got []string
	for _, k := range f.Tasks {
		if k.Type != "process" || k.Command != "se" || len(k.Args) != 3 || k.Args[0] != "tool" || k.Args[1] != "call-listener" || !slices.Contains(words(), k.Args[2]) {
			t.Errorf("the task %+v runs no word of the tool", k)
			continue
		}
		if got = append(got, k.Args[2]); k.IsBackground != (k.Args[2] == wordStart) || k.Label != "Call listener: "+k.Args[2] {
			t.Errorf("the task %+v", k)
		}
	}
	if !slices.Equal(got, []string{wordStart, wordStop, wordCheck}) {
		t.Errorf("the tasks run %q", got)
	}
}

// F60.f: map works on every system, for it reads text alone; an error of it has the form of the others.
func TestMapOnEverySystem(t *testing.T) {
	var out, errs strings.Builder
	m := machine{goos: "linux", stdin: strings.NewReader("RC1 stays.")}
	if code := run(m, []string{"map", "control/testdata/items.json", "-"}, &out, &errs); code != exitSilent || !strings.Contains(out.String(), `"draft": "RC1 stays."`) || errs.String() != "" {
		t.Errorf("%d %q %q", code, out.String(), errs.String())
	}
	out.Reset()
	if code := run(m, []string{"map", "nowhere", "-"}, &out, &errs); code != 2 || out.String() != "" || !strings.HasPrefix(errs.String(), "call-listener: error call-listener.input-unreadable: nowhere cannot be read") {
		t.Errorf("%d %q %q", code, out.String(), errs.String())
	}
}

// T4 (F60.d): the tool writes no file and opens no connection: no file of it imports a package of the network or starts a
// program, and none calls what writes.
func TestWritesAndSendsNothing(t *testing.T) {
	writes := []string{"Create", "CreateTemp", "WriteFile", "OpenFile", "Mkdir", "MkdirAll", "MkdirTemp", "Rename", "Remove", "RemoveAll", "Link", "Symlink", "Truncate"}
	for p, text := range code(t) {
		f, err := parser.ParseFile(token.NewFileSet(), p, text, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			name, _ := strconv.Unquote(i.Path.Value)
			if name == "net" || strings.HasPrefix(name, "net/") || name == "os/exec" || name == "plugin" || strings.Contains(name, ".") {
				t.Errorf("%s imports %s", p, name)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := s.X.(*ast.Ident); ok && x.Name == "os" && slices.Contains(writes, s.Sel.Name) {
					t.Errorf("%s calls os.%s", p, s.Sel.Name)
				}
			}
			return true
		})
		if m := regexp.MustCompile(`"(CreateFileW?|WriteFile|InternetOpen\w*|WSA\w*|ShellExecute\w*)"`).FindString(text); m != "" {
			t.Errorf("%s calls %s of Windows", p, m)
		}
	}
}

// T3 (F60.b, F60.c): the tool needs no administrator rights, and after a stop or a killed process nothing is to be restored. Its code names no call of Windows that sets
// a device, a default or a level.
func TestSetsNothing(t *testing.T) {
	for p, text := range code(t) {
		if m := regexp.MustCompile(`(?i)"(set\w*(default|volume|mute|level)\w*|runas)"|PolicyConfig|setMute|setMaster|setDefault|setChannel`).FindString(text); m != "" {
			t.Errorf("%s: %s", p, m)
		}
	}
	onlyReads(t)
}

// onlyReads holds each call of a method of Windows to the lists below. Windows knows a method by its number alone, so no
// name in the code shows that a call sets something. It reads the source of Windows, so it runs on every system.
func onlyReads(t *testing.T) {
	t.Helper()
	may := map[string][]int64{ // the numbers that the tool calls, by the header files of Windows; 0 to 2 are those of IUnknown
		"each":                 {2},                   // Release
		"IMMDeviceEnumerator":  {3, 4, 5},             // EnumAudioEndpoints, GetDefaultAudioEndpoint, GetDevice
		"IMMDeviceCollection":  {3, 4},                // GetCount, Item
		"IMMDevice":            {3, 4, 5, 6},          // Activate, OpenPropertyStore, GetId, GetState
		"IPropertyStore":       {5},                   // GetValue; 6 is SetValue
		"IAudioClient":         {3, 4, 6, 10, 11, 14}, // Initialize, GetBufferSize, GetCurrentPadding, Start, Stop, GetService
		"IAudioCaptureClient":  {3, 4, 5},             // GetBuffer, ReleaseBuffer, GetNextPacketSize
		"IAudioRenderClient":   {3, 4},                // GetBuffer, ReleaseBuffer
		"IAudioEndpointVolume": {9, 15},               // GetMasterVolumeLevelScalar, GetMute; 6, 7, 10, 11, 14, 17 and 18 set
	}
	is := map[string]string{ // the interface of each object that a function calls
		"release o":       "each",
		"usual c.enum":    "IMMDeviceEnumerator",
		"activate c.enum": "IMMDeviceEnumerator",
		"devices c.enum":  "IMMDeviceEnumerator",
		"devices all":     "IMMDeviceCollection",
		"usual o":         "IMMDevice",
		"activate o":      "IMMDevice",
		"describe o":      "IMMDevice",
		"property store":  "IPropertyStore",
		"stream client":   "IAudioClient",
		"close s.client":  "IAudioClient",
		"record s.client": "IAudioClient",
		"play s.client":   "IAudioClient",
		"room p.client":   "IAudioClient",
		"read r.service":  "IAudioCaptureClient",
		"write p.service": "IAudioRenderClient",
		"silent o":        "IAudioEndpointVolume",
	}

	windows := build.Default
	windows.GOOS, windows.GOARCH, windows.CgoEnabled = "windows", "amd64", false
	pkg, err := windows.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range pkg.GoFiles {
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	// The packages of Go are not read, so there are errors; the numbers and the names of the tool itself are known.
	p, _ := (&types.Config{Importer: none{}, Error: func(error) {}}).Check("main", fset, files, &info)
	object, _ := p.Scope().Lookup("object").(*types.TypeName)
	if object == nil {
		t.Fatal("the tool has no type object")
	}
	call, _, _ := types.LookupFieldOrMethod(object.Type(), true, p, "call")
	methods, _, _ := types.LookupFieldOrMethod(object.Type(), true, p, "methods")
	volume := p.Scope().Lookup("endpointVolume")
	if call == nil || methods == nil || volume == nil {
		t.Fatalf("the tool has no call %v, methods %v or endpointVolume %v", call, methods, volume)
	}

	got := map[string]map[int64]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			called := map[*ast.Ident]bool{}
			ast.Inspect(fn, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					s, ok := n.Fun.(*ast.SelectorExpr)
					if !ok || info.Uses[s.Sel] != call {
						return true
					}
					called[s.Sel] = true
					who := fn.Name.Name + " " + types.ExprString(s.X)
					of, m := is[who], info.Types[n.Args[0]].Value
					if of == "" || m == nil {
						t.Errorf("%s: %q calls the method %s: say in is which interface it is, and give a constant number", fset.Position(n.Pos()), who, types.ExprString(n.Args[0]))
						return true
					}
					i, _ := constant.Int64Val(m)
					if !slices.Contains(may[of], i) {
						t.Errorf("%s: %q calls the method %d of %s, which is not in the list of what the tool may call", fset.Position(n.Pos()), who, i, of)
					}
					if got[of] == nil {
						got[of] = map[int64]bool{}
					}
					got[of][i] = true
				case *ast.Ident:
					switch o := info.Uses[n]; {
					case o == nil:
					case o == call && !called[n], o == methods && fn.Name.Name != "call", o == volume && fn.Name.Name != "silent":
						t.Errorf("%s: %s uses %s past the list of what the tool may call", fset.Position(n.Pos()), fn.Name.Name, n.Name)
					}
				}
				return true
			})
		}
	}
	for of, want := range may {
		if n := slices.Sorted(maps.Keys(got[of])); !slices.Equal(n, want) {
			t.Errorf("the tool calls the methods %d of %s, and the list has %d", n, of, want)
		}
	}
}

// none gives no package.
type none struct{}

func (none) Import(string) (*types.Package, error) { return nil, errors.New("not read") }

// T8 (DEC-U81): each ID stands once in the code of the tool.
func TestToolIDsWrittenOnce(t *testing.T) {
	seen := map[string]int{}
	for _, text := range code(t) {
		for _, id := range regexp.MustCompile(`"call-listener\.[a-z-]+"`).FindAllString(text, -1) {
			seen[id]++
		}
	}
	if len(seen) < 4 {
		t.Errorf("the IDs: %v", seen)
	}
	for id, n := range seen {
		if n != 1 {
			t.Errorf("%s stands %d times", id, n)
		}
	}
}
