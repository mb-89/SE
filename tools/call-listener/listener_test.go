// serves: F60

package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// fake is the audio of a computer in memory.
type fake struct {
	ds     []device
	err    error
	closed int
}

func (f *fake) devices() ([]device, error) { return f.ds, f.err }
func (f *fake) close()                     { f.closed++ }

// call runs the tool on Windows with the audio s.
func call(s sound, args ...string) (code int, stdout, stderr string) {
	var out, errs strings.Builder
	code = run("windows", args, func() (sound, error) { return s, nil }, &out, &errs)
	return code, out.String(), errs.String()
}

// T1 (F62.d): on another system each word gives the one line and exit 2, and the devices are never read.
func TestOtherSystemSaysWindowsOnly(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		for _, args := range [][]string{nil, {"check"}, {"start"}, {"stop"}, {"nothing"}} {
			var out, errs strings.Builder
			code := run(goos, args, func() (sound, error) { t.Error("the devices are read"); return nil, nil }, &out, &errs)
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
			`if one of these records what the computer plays, it is this way: "Miks stereo (Realtek(R) Audio)"`, "name its devices yourself, as with a loop cable"}},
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
		{&fake{}, []string{"start"}, "call-listener.not-built: the call microphone is not built yet. Remedy: "},
		{&fake{}, []string{"stop"}, "call-listener.not-built: "},
		{&fake{}, nil, "call-listener.unknown-word: no word is given. Remedy: use start, stop or check."},
		{&fake{}, []string{"chekc"}, `call-listener.unknown-word: "chekc" is no word of the call listener. Remedy: use start, stop or check.`},
		{&fake{}, []string{"check", "now"}, `call-listener.unknown-word: "check now" is no word`},
		{&fake{err: errors.New("no service\nmore")}, []string{"check"}, "call-listener.list-failed: the audio devices cannot be listed: no service. Remedy: "},
	} {
		code, out, errs := call(c.s, c.args...)
		if code != 2 || out != "" || !strings.HasPrefix(errs, "call-listener: error "+c.want) || strings.Count(errs, "\n") != 1 {
			t.Errorf("%v: %d %q %q; want %q", c.args, code, out, errs, c.want)
		}
	}
}

// source gives the Go files of the tool without its tests, by name.
func source(t *testing.T) map[string]string {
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

// T4 (F60.d): the tool writes no file and opens no connection: no file of it imports a package of the network or starts a
// program, and none calls what writes.
func TestWritesAndSendsNothing(t *testing.T) {
	writes := []string{"Create", "CreateTemp", "WriteFile", "OpenFile", "Mkdir", "MkdirAll", "MkdirTemp", "Rename", "Remove", "RemoveAll", "Link", "Symlink", "Truncate"}
	for p, text := range source(t) {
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

// T3 (F60.b): the tool needs no administrator rights: it only reads the devices. Its code names no call of Windows that sets
// a device, a default or a level.
func TestSetsNothing(t *testing.T) {
	for p, text := range source(t) {
		if m := regexp.MustCompile(`(?i)"(set\w*(default|volume|mute|level)\w*|runas)"|PolicyConfig|setMute|setMaster|setDefault|setChannel`).FindString(text); m != "" {
			t.Errorf("%s: %s", p, m)
		}
	}
}

// T8 (DEC-U81): each ID stands once in the code of the tool.
func TestToolIDsWrittenOnce(t *testing.T) {
	seen := map[string]int{}
	for _, text := range source(t) {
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
