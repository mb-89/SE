package checks

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/testkit/golden"
)

// shellLineOf gives a shell line that a list entry's match names: {dev} is main, {release} is release, * is a word;
// a path entry becomes a write to the path.
func shellLineOf(e entry, path bool) string {
	if path {
		return "echo x > " + strings.TrimSuffix(strings.ReplaceAll(e.Match, "*", "x"), "/") + map[bool]string{true: "/x", false: ""}[strings.HasSuffix(e.Match, "/")]
	}
	r := strings.NewReplacer("{dev}", "main", "{release}", "release", "*", "x")
	return r.Replace(e.Match)
}

// verdicts gives the guard's reading of each entry's line of the lists: refused with module, entry, cause and
// remedy, or its hits, or allowed.
func verdicts() map[string]string {
	paths, commands, _ := lists(sio.IO{})
	out := map[string]string{}
	add := func(e entry, path bool) {
		ln := shellLineOf(e, path)
		rd := read(ln, map[string]string{"HOME": "/home/p"})
		var v []string
		if rd.refuse != nil {
			v = append(v, fmt.Sprintf("refuse %s %s | %s | %s", rd.refuse.module, rd.refuse.entry, rd.refuse.cause, rd.refuse.remedy))
		}
		for _, h := range rd.hits {
			v = append(v, fmt.Sprintf("hit %s %s %s | %s | %s", h.module, h.Match, h.Do, h.Cause, h.Remedy))
		}
		for _, t := range rd.targets {
			v = append(v, "target "+t)
		}
		sort.Strings(v)
		out[e.module+": "+ln] = strings.Join(v, "\n")
	}
	for _, e := range paths {
		add(e, true)
	}
	for _, e := range commands {
		add(e, false)
	}
	return out
}

// T1 of MOD1.6 (card): every entry of the four lists, run through the guard, gives the verdict of the golden file,
// first written from the installed lists before they moved into the modules.
func TestEachBlockedCommandStillBlocked(t *testing.T) {
	got := verdicts()
	if golden.Renew() {
		b, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile("testdata/blocklist-verdicts.json", append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile("testdata/blocklist-verdicts.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) < 20 {
		t.Fatalf("%d lines in the golden file; want every entry of the four lists", len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s; remedy: %s\n got  %q\n want %q", k, golden.Remedy(t), got[k], w)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s: a new entry; remedy: %s", k, golden.Remedy(t))
		}
	}
}

// T2 of MOD1.6: the lists from the doors' module.yaml hold the same entries as the four installed lists before the
// move (testdata/blocklist-entries.json, written from them).
func TestBlocklistsFromModules(t *testing.T) {
	type e struct{ Module, Match, Do, Cause, Remedy string }
	b, err := os.ReadFile("testdata/blocklist-entries.json")
	if err != nil {
		t.Fatal(err)
	}
	var want []e
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	paths, commands, found := lists(sio.IO{})
	var got []e
	for _, x := range append(paths, commands...) {
		got = append(got, e{x.module, x.Match, x.Do, x.Cause, x.Remedy})
	}
	key := func(l []e) []string {
		var out []string
		for _, x := range l {
			out = append(out, fmt.Sprint(x))
		}
		sort.Strings(out)
		return out
	}
	if g, w := key(got), key(want); strings.Join(g, "\n") != strings.Join(w, "\n") || len(found) > 0 {
		t.Errorf("entries\n got  %v\n want %v\n findings %v", g, w, found)
	}
}

// T3 of MOD1.6: the installation holds no checks/ folder any more.
func TestNoInstalledChecks(t *testing.T) {
	if _, err := os.Stat("../../installer/install/release/checks"); err == nil {
		t.Error("se/installer/install/release/checks still exists; want the lists in the doors' module.yaml")
	}
}
