package sedoc

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/resolve"
	"se/std"
)

// Run is the part of the sedoc module (MOD1.9.2 H2): it makes sedoc, the write gate of SE documents, the responder
// of doc/create, doc/patch, doc/get and doc/render in each workspace the hub opens (SET1.1, D1).
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(func(top string, hb sio.Hub) func() { return start(h.Memory, env, top, hb) })
	return func() {}, nil
}

// start starts sedoc on the bus h of the workspace at top and gives its stop.
func start(mem *files.Memory, env map[string]string, top string, h sio.Hub) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	fs := files.Real{Root: top, Rules: files.Rules{Owners: Owners(files.Owners(owned.Owners)), Local: owned.Local,
		Temp: tempDir(env), Install: home + "/.se", Home: home}, Clock: clock.Real{}, Memory: mem}
	stop, err := (&Service{Files: fs, Clock: clock.Real{}, Std: std.FS}).Serve(p)
	if err != nil {
		return func() {}
	}
	return stop
}

// tempDir gives the folder of temporary files that env names, as the OS does: TMPDIR, TEMP or TMP, else /tmp.
func tempDir(env map[string]string) string {
	for _, k := range []string{"TMPDIR", "TEMP", "TMP"} {
		if d := env[k]; d != "" {
			return d
		}
	}
	return "/tmp"
}
