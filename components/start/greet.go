package start

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func wallNow() float64 { return float64(time.Now().UnixNano()) / 1e9 }

// Loader is the Run of the loaders' commands: a child process without the caller's VIRTUAL_ENV,
// uv's deprecated UV_NATIVE_TLS as UV_SYSTEM_CERTS, as the documentation build runs obs, and
// nothing on its standard input.
func Loader(ctx context.Context, dir string, argv []string) (string, string, int, error) {
	return loader(ctx, dir, argv, nil)
}

// LoaderFed is Loader with the file at stdin on the program's standard input.
func LoaderFed(ctx context.Context, dir string, argv []string, stdin string) (string, string, int, error) {
	f, err := os.Open(stdin)
	if err != nil {
		return "", "", -1, err
	}
	defer f.Close()
	return loader(ctx, dir, argv, f)
}

func loader(ctx context.Context, dir string, argv []string, stdin io.Reader) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Stdin = stdin
	cmd.Dir = dir
	var env []string
	native, certs := "", false
	for _, entry := range os.Environ() {
		name, value, _ := strings.Cut(entry, "=")
		switch name {
		case "VIRTUAL_ENV":
			continue
		case "UV_NATIVE_TLS":
			native = value
			continue
		case "UV_SYSTEM_CERTS":
			certs = true
		}
		env = append(env, entry)
	}
	if native != "" && !certs {
		env = append(env, "UV_SYSTEM_CERTS=1")
	}
	cmd.Env = append(env, Env(ctx)...)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out.String(), errs.String(), exit.ExitCode(), nil
	}
	if err != nil {
		return out.String(), errs.String(), -1, err
	}
	return out.String(), errs.String(), 0, nil
}

// resolved is path absolute, its links followed, as Python's Path.resolve answers it.
func resolved(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if r, err := filepath.EvalSymlinks(path); err == nil {
		path = r
	}
	return filepath.Clean(path)
}

// Status is `se start-status`: the session's greeting, as SessionStart hook JSON with Hook, the
// start report and what the start found for the session with Greeting, else the full status. It
// answers the text to print and the exit code.
func Status(ctx context.Context, w World, req StatusRequest) (string, int) {
	se := resolved(req.SE)
	root := req.Root
	if root != "" {
		root = resolved(root)
	}
	var switched []string
	if checkout := SECheckout(se, root); checkout != "" {
		switched, se = checkoutLines(se, checkout), checkout
	}
	cache := req.Cache
	if cache == "" {
		cache = DefaultCache(w.Env)
	}
	cache = expand(cache)
	report := ReadStatus(ctx, w, se, root, req.Local, cache, req.Offline)
	a := &asker{run: w.Run, answers: map[[2]string]Object{}}
	told := Kern{req.KernBin, req.KernFailed, req.KernOff}
	kern := KernLine(ctx, se, kernRoot(se, root), told, a.ask)
	found := append(append(kern, WithoutKern(kern, req.Host)...), CopilotGuards(root, req.Host)...)
	if !req.Hook && !req.Greeting {
		full, err := Full(report, se, w.Env)
		if err != nil {
			return "se start-status: " + err.Error(), 2
		}
		out := append(append(append(append([]string(nil), req.Notes...), full[:1]...), found...), full[1:]...)
		return strings.Join(out, "\n"), 0
	}
	loaded, stops := LoadRequired(ctx, w, se, root, req.Local, told, a.ask)
	report.Required = loaded
	report.Versions, report.Agreement = Versions(se, root, kernBinary(told, kernRoot(se, root)), req.Host, w.Env)
	hooks := HooksTest(ctx, se, root)
	report.Hooks = &hooks
	var probes []Probe
	if w.Probe != nil {
		probes = w.Probe()
	}
	report.Capabilities = Battery(ctx, probes, ProbeInput{Report: report, SE: se, Root: root, World: w,
		Binary: kernBinary(told, kernRoot(se, root))}, w.Now())
	var session []string
	if err := WriteRecord(RecordPath(se, root), report.Capabilities); err != nil {
		session = append(session, "Capability record not kept: "+err.Error())
	}
	notes := append(stops, req.Notes...)
	lines, err := Greeting(report, se)
	if err == nil && req.Full {
		var details []string
		if details, err = Details(report, se); err == nil {
			lines = append(lines, details...)
		}
	}
	if err != nil {
		lines = []string{Stop + ": the start report cannot be written: " + err.Error()}
	}
	session = append(append(append(session, switched...), found...), SessionLines(report, se, w.Env)...)
	if req.Hook {
		return HookOutput(lines, notes, w.Self, se, req.Host, w.Env, session), 0
	}
	shown := ShownNotes(notes)
	var rest []string
	for _, n := range notes {
		if !contains(shown, n) {
			rest = append(rest, n)
		}
	}
	return Handed(append(shown, lines...), append(rest, session...)), 0
}
