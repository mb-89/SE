package programs

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io/port"
)

// WindowsCommandLine builds the command line that Windows gives to the program: the program path, then each
// argument quoted so that CommandLineToArgvW and the C runtime give it back unchanged (PR1 P5). It is a pure
// function, so the quoting is tested on every system; Real uses it on Windows.
//
// The program path is quoted whole: Windows reads the first word without backslash escapes. An argument is quoted
// when it is empty or holds a space, a tab, a line break or a quote. Inside, a quote gets a backslash, and the
// backslashes before a quote or before the closing quote are doubled.
func WindowsCommandLine(program string, args []string) (string, error) {
	if strings.ContainsAny(program, "\"\x00") {
		return "", &sio.Refused{Msg: "the program path " + program + " holds a quote or a NUL byte; no Windows " +
			"path can hold one"}
	}
	if err := checkArgs(program, args); err != nil {
		return "", err
	}
	var b strings.Builder
	if strings.ContainsAny(program, " \t") {
		b.WriteString(`"` + program + `"`)
	} else {
		b.WriteString(program)
	}
	for _, a := range args {
		b.WriteByte(' ')
		quoteWindows(&b, a)
	}
	return b.String(), nil
}

// quoteWindows writes one argument with the quoting of WindowsCommandLine.
func quoteWindows(b *strings.Builder, a string) {
	if a != "" && !strings.ContainsAny(a, " \t\n\v\"") {
		b.WriteString(a)
		return
	}
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(a); i++ {
		switch c := a[i]; c {
		case '\\':
			slashes++
			b.WriteByte(c)
		case '"':
			b.WriteString(strings.Repeat(`\`, slashes+1))
			b.WriteByte(c)
			slashes = 0
		default:
			slashes = 0
			b.WriteByte(c)
		}
	}
	b.WriteString(strings.Repeat(`\`, slashes))
	b.WriteByte('"')
}

// viaShell says whether Windows runs the program file through cmd.exe: a batch file (.bat or .cmd, in any case).
// cmd.exe reads the arguments of a batch file with its own rules, which no argument list makes safe (PR1 P4).
func viaShell(path string) bool {
	p := strings.ToLower(path)
	return strings.HasSuffix(p, ".bat") || strings.HasSuffix(p, ".cmd")
}

// noStart is the error of a program that is there and that this machine cannot start: for its caller it is not installed.
type noStart struct{ error }

func (e noStart) Unwrap() []error { return []error{e.error, sio.ErrNotInstalled} }

// batchRefused is the refusal of a program that Windows would run through cmd.exe.
func batchRefused(name, path string) error {
	return noStart{&sio.Refused{Msg: name + " is the batch file " + path + ", which Windows runs through cmd.exe; SE runs " +
		"no program through a shell; remedy: install the program's own .exe and put it first on the PATH"}}
}

// checkArgs refuses an argument that no system can pass: one with a NUL byte.
func checkArgs(name string, args []string) error {
	for i, a := range args {
		if strings.ContainsRune(a, 0) {
			return &sio.Refused{Msg: "argument " + strconv.Itoa(i+1) + " of " + name + " holds a NUL byte, which no " +
				"program can get; remedy: leave the NUL byte out"}
		}
	}
	return nil
}

// ChildEnv gives the environment of a started program: base without the keys of hub, then the pairs of hub in
// the order of their keys. With no hub, base stays as it is.
func ChildEnv(base []string, hub map[string]string) []string {
	if len(hub) == 0 {
		return base
	}
	out := without(base, func(k string) bool { _, ok := hub[k]; return ok })
	for _, k := range slices.Sorted(maps.Keys(hub)) {
		out = append(out, k+"="+hub[k])
	}
	return out
}

// without gives a copy of the environment env with no variable whose name drop says yes to.
func without(env []string, drop func(name string) bool) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return drop(k)
	})
}
