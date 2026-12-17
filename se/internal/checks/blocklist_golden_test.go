package checks

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	sio "se/internal/io"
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
// written from the installed lists before they moved into the modules (SE_WRITE_VERDICTS=1).
func TestEachBlockedCommandStillBlocked(t *testing.T) {
	got := verdicts()
	if os.Getenv("SE_WRITE_VERDICTS") == "1" {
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
			t.Errorf("%s:\n got  %q\n want %q", k, got[k], w)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s: a new entry", k)
		}
	}
}
