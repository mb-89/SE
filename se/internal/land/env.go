package land

import (
	"maps"
	"slices"
	"strings"

	doors "se/internal/gate"
	sio "se/internal/io"
)

// The tests of a release run with variables that are known. Any other one could leave a test out, or run it on other code, and nobody would
// hear of it: a plugin of pytest, an option of Node. A project whose tests need one names it, and the report names it too.

// EnvKey is the setting with the names of the further variables, with commas or blanks between them.
const EnvKey = "release.env"

// usual are the variables that every run of the tests gets: who and where the person is, the way to the network, and where the tools of a
// language stand and keep their caches. GOFLAGS is judged by itself (testsel.Filtered).
func usual() []string {
	return []string{"PATH", "HOME", "USER", "LOGNAME", "SHELL", "LANG", "LANGUAGE", "TZ", "TERM", "TMPDIR", "TEMP", "TMP", "PWD", "CI", "DISPLAY",
		"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "SSL_CERT_FILE", "SSL_CERT_DIR", "CURL_CA_BUNDLE", "REQUESTS_CA_BUNDLE", "NODE_EXTRA_CA_CERTS", "PIP_CERT", "GIT_SSL_CAINFO",
		"GOFLAGS", "GOPATH", "GOROOT", "GOBIN", "GOCACHE", "GOMODCACHE", "GOPROXY", "GONOPROXY", "GOPRIVATE", "GOSUMDB", "GONOSUMDB", "GOTOOLCHAIN", "GOOS", "GOARCH",
		"VIRTUAL_ENV", "CONDA_PREFIX", "PYENV_ROOT", "NVM_DIR", "JAVA_HOME", "ANDROID_HOME", "CARGO_HOME", "RUSTUP_HOME", "DOTNET_ROOT", "GEM_HOME", "PLAYWRIGHT_BROWSERS_PATH", "NPM_CONFIG_CACHE",
		"SYSTEMROOT", "SYSTEMDRIVE", "WINDIR", "COMSPEC", "PATHEXT", "OS", "USERPROFILE", "USERNAME", "USERDOMAIN", "COMPUTERNAME", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA", "PROGRAMDATA",
		"ALLUSERSPROFILE", "PUBLIC", "PROGRAMFILES", "PROGRAMFILES(X86)", "PROGRAMW6432", "COMMONPROGRAMFILES", "COMMONPROGRAMFILES(X86)", "COMMONPROGRAMW6432", "NUMBER_OF_PROCESSORS"}
}

// families begin the names of more of them: the languages of the person, the folders of the desktop, the processor, and what SE itself reads.
func families() []string { return []string{"LC_", "XDG_", "PROCESSOR_", "SE_"} }

// known gives x with the usual variables alone and those of more, for its programs too, and the names that were left out.
func known(x sio.IO, more []string) (sio.IO, []string) {
	keep := func(name string) bool {
		up := strings.ToUpper(name)
		return slices.Contains(usual(), up) || slices.Contains(more, name) || slices.Contains(sio.Marks(), name) ||
			slices.ContainsFunc(families(), func(f string) bool { return strings.HasPrefix(up, f) })
	}
	var left []string
	env := maps.Clone(x.Env)
	for _, k := range slices.Sorted(maps.Keys(env)) {
		if !keep(k) {
			delete(env, k)
			left = append(left, k)
		}
	}
	x.Env = env
	if g, ok := doors.As[interface {
		Among(keep func(name string) bool) sio.Programs
	}](x.Programs, doors.Call{Thing: "programs", Name: "Among", Changes: true}); ok {
		x.Programs = g.Among(keep)
	}
	return x, left
}

// names gives the names in the value of EnvKey.
func names(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
}
