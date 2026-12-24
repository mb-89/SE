package terms

import (
	"encoding/json"
	"errors"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
)

// H-5: the start in the range comes from the user name; the walk goes round the range; a full range gives
// hub.port.none.
func TestPortChoice(t *testing.T) {
	a, b := StartAt("alice"), StartAt("bob")
	for _, p := range []int{a, b} {
		if p < First || p > Last {
			t.Fatalf("start %d is out of %d..%d", p, First, Last)
		}
	}
	if a == b {
		t.Errorf("alice and bob start at one port %d", a)
	}
	if StartAt("alice") != a {
		t.Error("the start of one user changes")
	}
	if p, err := Choose(a, func(int) bool { return false }); err != nil || p != a {
		t.Errorf("all free: %d, %v; want %d", p, err, a)
	}
	taken := map[int]bool{}
	for p := a; p <= Last; p++ {
		taken[p] = true
	}
	if p, err := Choose(a, func(p int) bool { return taken[p] }); a != First && (err != nil || p != First) {
		t.Errorf("the top of the range taken: %d, %v; want the walk round to %d", p, err, First)
	}
	_, err := Choose(a, func(int) bool { return true })
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.HubPortNone || r.Remedy == "" {
		t.Errorf("a full range: %v; want the refusal %s with a remedy", err, errid.HubPortNone)
	}
	if Last-First+1 != 32 || First != 27183 {
		t.Errorf("the range %d..%d", First, Last)
	}
}

// The config folder of each system, and SE_HUB_DIR first.
func TestConfigPath(t *testing.T) {
	for _, c := range []struct {
		env        map[string]string
		goos, want string
	}{
		{map[string]string{}, "linux", "/h/.config/se/hook.json"},
		{map[string]string{"XDG_CONFIG_HOME": "/x"}, "linux", "/x/se/hook.json"},
		{map[string]string{}, "darwin", "/h/Library/Application Support/se/hook.json"},
		{map[string]string{"APPDATA": `C:\Users\u\AppData\Roaming`}, "windows", `C:\Users\u\AppData\Roaming/se/hook.json`},
		{map[string]string{}, "windows", "/h/AppData/Roaming/se/hook.json"},
		{map[string]string{"SE_HUB_DIR": "/run/x"}, "linux", "/run/x/hook.json"},
	} {
		if got := ConfigPath(c.env, c.goos, "/h"); got != c.want {
			t.Errorf("%s %v: %q; want %q", c.goos, c.env, got, c.want)
		}
	}
}

// A broken hook.json is an error with an ID; a good one reads back.
func TestDecode(t *testing.T) {
	var r *msg.Refusal
	if _, err := Decode([]byte(`{"port":"x"}`)); !errors.As(err, &r) || r.ID != errid.HubPortConfig {
		t.Errorf("broken: %v; want %s", err, errid.HubPortConfig)
	}
	if _, err := Decode([]byte(`{"port":27190}`)); !errors.As(err, &r) || r.ID != errid.HubPortConfig {
		t.Errorf("no token: %v; want %s", err, errid.HubPortConfig)
	}
	c := Config{Port: 27190, Token: "t"}
	if got, err := Decode(c.Bytes()); err != nil || got != c {
		t.Errorf("round trip: %+v, %v", got, err)
	}
	var m map[string]any
	if json.Unmarshal(c.Bytes(), &m) != nil || len(m) != 2 {
		t.Errorf("hook.json: %s", c.Bytes())
	}
}

func TestPathsAndURIs(t *testing.T) {
	for uri, p := range map[string]string{"file:///w/a%20b.md": "/w/a b.md", "file:///c%3A/w/x.md": "c:/w/x.md", "file:///C:/w": "C:/w",
		"file://host/share/x.md": "//host/share/x.md", "file://localhost/w/": "/w", "untitled:Untitled-1": "", "": ""} {
		if got := PathOf(uri); got != p {
			t.Errorf("PathOf(%s) = %q; want %q", uri, got, p)
		}
	}
	for _, c := range [][3]string{{"/w", "a b/ü.md", "file:///w/a%20b/%C3%BC.md"}, {"C:/w", "x.md", "file:///C%3A/w/x.md"}, {"//host/share", "x.md", "file://host/share/x.md"}} {
		if got := URIOf(c[0], c[1]); got != c[2] || PathOf(got) != c[0]+"/"+c[1] {
			t.Errorf("URIOf(%s, %s) = %s, and back %s; want %s", c[0], c[1], got, PathOf(got), c[2])
		}
	}
}
