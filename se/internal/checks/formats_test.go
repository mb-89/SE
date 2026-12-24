package checks

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/learn/raid"
)

// C09, chk-116: se raid writes only what the template of an entry allows, and se check finds nothing in it.
func TestSeRaidHoldsToTheTemplate(t *testing.T) {
	x := ruleWorld(t, map[string]string{})
	for _, c := range []struct {
		args string
		no   string // a part of the refusal, "" for an entry that is written
	}{
		{"risk|Late|--p|2|--i|3", ""},
		{"risk|Late|--p|2|--i|5|--tripwire|no mail: by May|--fallback|wait|--source|1.6 Top risks|--check|test -f x", ""},
		{"issue|17", ""},
		{"assumption|# no title: a 'text'", ""},
		{"dependency|yes", ""},
		{"risk|Late", "the entry has no impact"},
		{"risk|Late|--p|2|--i|4", "the entry has no tripwire"},
		{"risk|Late|--p|6|--i|1", "the field probability is 6"},
		{"risk|Late|--p|high|--i|1", "the field probability is \"high\""},
	} {
		a := raid.Raid(x, append([]string{"add"}, strings.Split(c.args, "|")...), "", RaidGate)
		if c.no != "" {
			if a.Kind != cli.Refusal || a.Note.ID != errid.LearnRaidEntry || !strings.Contains(a.Note.Cause, c.no) || !strings.Contains(a.Note.Remedy, "se raid add <risk|") {
				t.Errorf("%s: %+v; want %q", c.args, a, c.no)
			}
			continue
		}
		if a.Kind != cli.Done {
			t.Errorf("%s: %+v", c.args, a)
		}
	}
	names, _ := x.Files.List("raid")
	if len(names) != 5 {
		t.Fatalf("the register has %q; want the 5 entries that the template allows", names)
	}
	for _, n := range names {
		id := strings.TrimSuffix(n, ".md")
		if a := raid.Raid(x, []string{"close", id, "--reason", "it's: over"}, "", RaidGate); a.Kind != cli.Done {
			t.Errorf("%+v", a)
		}
		b, _ := x.Files.Read("raid/" + n)
		if cause, _ := RaidGate("raid/"+n, string(b)); cause != "" || !strings.Contains(string(b), "state: 'closed: it''s: over'") {
			t.Errorf("%s: %q\n%s", n, cause, b)
		}
	}
}
