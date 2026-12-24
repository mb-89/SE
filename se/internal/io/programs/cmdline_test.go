package programs

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io/port"
)

// argv splits a Windows command line as CommandLineToArgvW and the C runtime (since 2008) do. The first word is
// the program: quotes group it, a backslash is a plain character. In the arguments, 2n backslashes before a quote
// give n backslashes and the quote opens or closes a group; 2n+1 give n backslashes and a quote; other
// backslashes are plain; inside a group, two quotes give one quote. A space or a tab outside a group ends a word.
func argv(line string) []string {
	var out []string
	i := 0
	var prog strings.Builder
	quoted := false
	for ; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			quoted = !quoted
			continue
		}
		if !quoted && (c == ' ' || c == '\t') {
			break
		}
		prog.WriteByte(c)
	}
	out = append(out, prog.String())
	for {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			return out
		}
		var w strings.Builder
		quoted = false
		for i < len(line) {
			c := line[i]
			if c == '\\' {
				n := 0
				for i < len(line) && line[i] == '\\' {
					n++
					i++
				}
				if i < len(line) && line[i] == '"' {
					w.WriteString(strings.Repeat(`\`, n/2))
					if n%2 == 1 {
						w.WriteByte('"')
						i++
					}
					continue
				}
				w.WriteString(strings.Repeat(`\`, n))
				continue
			}
			if c == '"' {
				if quoted && i+1 < len(line) && line[i+1] == '"' {
					w.WriteByte('"')
					i += 2
					continue
				}
				quoted = !quoted
				i++
				continue
			}
			if !quoted && (c == ' ' || c == '\t') {
				break
			}
			w.WriteByte(c)
			i++
		}
		out = append(out, w.String())
	}
}

// The parser of the test reads known lines as Windows does (Microsoft's table of examples).
func TestArgvParser(t *testing.T) {
	for line, want := range map[string][]string{
		`p "abc" d e`:         {"p", "abc", "d", "e"},
		`p a\\b d"e f"g h`:    {"p", `a\\b`, "de fg", "h"},
		`p a\\\"b c d`:        {"p", `a\"b`, "c", "d"},
		`p a\\\\"b c" d e`:    {"p", `a\\b c`, "d", "e"},
		`p a"b"" c d`:         {"p", `ab" c d`},
		`"C:\a b\p.exe" x ""`: {`C:\a b\p.exe`, "x", ""},
	} {
		if got := argv(line); !slices.Equal(got, want) {
			t.Errorf("%s: %q; want %q", line, got, want)
		}
	}
}

// hard holds the arguments that break naive quoting.
var hard = []string{
	"", " ", "a b", `"`, `""`, `\`, `\\`, `a\`, `a\\`, `a b\`, `a b\\`, `\"`, `\\"`, `a"b`, `a\"b`, `"a b"`,
	"\t", "a\tb", `C:\Program Files\x\`, `%PATH%`, `a&b|c<d>e^f`, `!x!`, `(a)`, "é 日本", `'single'`, "--x=\"a b\"",
	"a\nb", "-", "*", "?", `\\server\share\`,
}

// T8, the card: a quoted argument arrives unchanged on Windows. Each hard argument, and random ones, come back from
// the command line unchanged; the program path with a space comes back too.
func TestWindowsCommandLineRoundTrip(t *testing.T) {
	check := func(prog string, args []string) {
		t.Helper()
		line, err := WindowsCommandLine(prog, args)
		if err != nil {
			t.Fatalf("%q: %v", args, err)
		}
		if got := argv(line); !slices.Equal(got, append([]string{prog}, args...)) {
			t.Errorf("%q gave the line %s, which Windows reads as %q", args, line, got)
		}
	}
	for _, a := range hard {
		check(`C:\Program Files\Vale\vale.exe`, []string{a})
		check(`C:\Go\bin\go.exe`, []string{"x", a, "y"})
	}
	check(`C:\Go\bin\go.exe`, hard)
	check(`C:\Go\bin\go.exe`, nil)
	rnd := rand.New(rand.NewSource(1))
	alphabet := []string{"a", " ", "\t", `"`, `\`, "é", "%", "^", "&", "|", "<", ">", "'", "!"}
	for range 3000 {
		args := make([]string, rnd.Intn(4))
		for j := range args {
			var b strings.Builder
			for range rnd.Intn(8) {
				b.WriteString(alphabet[rnd.Intn(len(alphabet))])
			}
			args[j] = b.String()
		}
		check(`C:\a b\p.exe`, args)
	}
}

// A program path with a quote cannot be on Windows; it is refused, as is a NUL byte in an argument.
func TestWindowsCommandLineRefuses(t *testing.T) {
	if _, err := WindowsCommandLine(`C:\a"b.exe`, nil); err == nil {
		t.Error("a quote in the program path")
	}
	if _, err := WindowsCommandLine(`C:\p.exe`, []string{"a\x00b"}); err == nil {
		t.Error("a NUL byte in an argument")
	}
}

// T9: Windows runs a batch file through cmd.exe; such a program is refused (P4).
func TestBatchFilesRefused(t *testing.T) {
	for p, want := range map[string]bool{
		`C:\npm\jest.cmd`: true, `C:\x\vale.BAT`: true, `C:\x\run.Cmd`: true,
		`C:\Go\bin\go.exe`: false, "/usr/bin/vale": false, `C:\x\cmd.exe.txt`: false,
	} {
		if got := viaShell(p); got != want {
			t.Errorf("viaShell(%s) = %v", p, got)
		}
	}
}

// T10: an argument with a NUL byte is refused on every system, before a start.
func TestNulArgumentRefused(t *testing.T) {
	if err := checkArgs("go", []string{"ok", "a\x00b"}); err == nil {
		t.Fatal("a NUL byte passed")
	}
	if err := checkArgs("go", hard); err != nil {
		t.Fatalf("a hard argument: %v", err)
	}
}

// T11: the token and the workspace of the open bus replace inherited ones; with no bus, base stays.
func TestChildEnv(t *testing.T) {
	base := []string{"PATH=/bin", "SE_WORKSPACE_TOKEN=old", "HOME=/h", "SE_WORKSPACE=old-ws"}
	got := ChildEnv(base, map[string]string{"SE_WORKSPACE_TOKEN": "new", "SE_WORKSPACE": "brake-rig-1a2b3c4d"})
	want := []string{"PATH=/bin", "HOME=/h", "SE_WORKSPACE=brake-rig-1a2b3c4d", "SE_WORKSPACE_TOKEN=new"}
	if !slices.Equal(got, want) {
		t.Errorf("%q; want %q", got, want)
	}
	if got := ChildEnv(base, nil); !slices.Equal(got, base) {
		t.Errorf("no bus: %q", got)
	}
}

// Only a program that runs SE gets the variables of the hub: go runs tests, and a test with the token of the person
// would write into the person's workspace. Neither the open bus nor an agent that started se passes them on.
func TestATestGetsNothingOfTheHub(t *testing.T) {
	base := []string{"PATH=/bin", "SE_WORKSPACE_TOKEN=old", "SE_WORKSPACE=old-ws", "SE_HUB_DIR=/run/se"}
	bus := func() map[string]string { return map[string]string{"SE_WORKSPACE_TOKEN": "new", "SE_WORKSPACE": "ws"} }
	for _, r := range []Real{{Env: base}, {Env: base, Hub: bus}} {
		for name, want := range map[string]bool{"go": false, "pytest": false, "jest": false, "node": false, "claude": true, "sh": true} {
			c, err := r.command(name, name, nil, nil, joins(name))
			if err != nil {
				t.Fatal(err)
			}
			got := slices.ContainsFunc(c.Env, func(kv string) bool { return strings.HasPrefix(kv, "SE_") })
			if got != want || !slices.Contains(c.Env, "PATH=/bin") {
				t.Errorf("%s gets %q; want the variables of the hub: %v", name, c.Env, want)
			}
		}
	}
}

// A program that this machine cannot start counts as not installed, and its error says which one and why.
func TestAProgramThatDoesNotStart(t *testing.T) {
	batch := batchRefused("jest", `C:\npm\jest.cmd`)
	var ref *sio.Refused
	if !errors.Is(batch, sio.ErrNotInstalled) || !errors.As(batch, &ref) {
		t.Errorf("a batch file: %v", batch)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, (Real{}).File("jest")), []byte("#!/no/such/node\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := Real{Dir: dir, Env: []string{"PATH=" + dir}}
	if _, err := r.Run("jest", nil, ""); !errors.Is(err, sio.ErrNotInstalled) || !strings.HasPrefix(err.Error(), "jest does not start: ") {
		t.Errorf("a file that does not run: %v", err)
	}
	if _, err := r.Run("jest", []string{"a\x00"}, ""); err == nil || errors.Is(err, sio.ErrNotInstalled) {
		t.Errorf("an argument that no program can get: %v", err)
	}
}

// An agent that SE starts is a session of its own: it gets no variable that says which session, and which surface, SE itself
// runs in. Any other program keeps them.
func TestAnAgentIsItsOwnSession(t *testing.T) {
	r := Real{Env: []string{"PATH=/bin", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s1", "CLAUDE_CODE_ENTRYPOINT=remote", "CLAUDE_CONFIG_DIR=/c"},
		Hub: func() map[string]string { return map[string]string{"SE_WORKSPACE": "w"} }}
	for name, want := range map[string][]string{
		"claude":  {"PATH=/bin", "CLAUDE_CONFIG_DIR=/c", "SE_WORKSPACE=w"},
		"copilot": {"PATH=/bin", "CLAUDE_CONFIG_DIR=/c", "SE_WORKSPACE=w"},
		"go":      {"PATH=/bin", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s1", "CLAUDE_CODE_ENTRYPOINT=remote", "CLAUDE_CONFIG_DIR=/c"},
	} {
		c, err := r.command(name, "/bin/"+name, nil, nil, joins(name))
		if err != nil {
			t.Fatal(err)
		}
		got := slices.DeleteFunc(slices.Clone(c.Env), func(kv string) bool { return strings.HasPrefix(strings.ToUpper(kv), "SYSTEMROOT=") })
		if !slices.Equal(got, want) {
			t.Errorf("%s gets %q; want %q", name, got, want)
		}
	}
}
