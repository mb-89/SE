package settings

import (
	"strings"
	"testing"

	"se/internal/io/files"
)

// F51.a: what stood before the first change that is not the person's counts, for each place, and of two places the stricter value.
func TestBeforeAgents(t *testing.T) {
	const key, other = "rule.chk-001.level", "rule.chk-002.on"
	const chat = "c1"
	line := func(no, by, in, key, was, more string) string {
		return `{"no":` + no + `,"by":"` + by + `","in":"` + in + `","key":"` + key + `","was":` + was + more + `}`
	}
	for _, c := range []struct {
		name    string
		records []string
		entries map[string]Entry
		chat    string
		want    map[string]Lowered
	}{
		{"nothing", nil, nil, chat, map[string]Lowered{}},
		{"the first of two", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), line("2", "agent", ProjectFile, key, `"warning"`, "")}, nil, "",
			map[string]Lowered{key: {"error", "agent", 1}}},
		{"the person last", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), line("2", "person", ProjectFile, key, `"warning"`, "")}, nil, "", map[string]Lowered{}},
		{"after the person", []string{line("1", "person", ProjectFile, key, `"error"`, ""), line("2", "agent", ProjectFile, key, `"warning"`, "")}, nil, "",
			map[string]Lowered{key: {"warning", "agent", 2}}},
		{"a change that was not written", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), `{"void":1}`}, nil, "", map[string]Lowered{}},
		{"two places", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), line("2", "agent", ChatFile(chat), key, `"warning"`, "")}, nil, chat,
			map[string]Lowered{key: {"error", "agent", 1}}},
		{"another chat", []string{line("1", "agent", ChatFile("c2"), key, `"error"`, "")}, nil, chat, map[string]Lowered{}},
		{"a chat, for a release", []string{line("1", "agent", ChatFile(chat), key, `"error"`, "")}, nil, "", map[string]Lowered{}},
		{"by hand", []string{line("1", "hand", ProjectFile, other, `true`, "")}, nil, "", map[string]Lowered{other: {true, "hand", 1}}},
		{"no check", []string{line("1", "agent", ProjectFile, "process.size", `"full"`, "")}, nil, "", map[string]Lowered{}},
		{"an entry of another machine", nil, map[string]Entry{key: {Value: "off", By: "agent", Was: "error"}, other: {Value: false, By: "person", Was: true}}, "",
			map[string]Lowered{key: {"error", "agent", 0}}},
	} {
		f := files.NewFake(files.Rules{})
		if err := f.Seed(recordsFile, []byte(strings.Join(c.records, "\n")+"\n")); err != nil {
			t.Fatal(err)
		}
		got, err := BeforeAgents(f, c.chat, []map[string]Entry{c.entries})
		if err != nil || len(got) != len(c.want) {
			t.Errorf("%s: %v %v; want %v", c.name, got, err, c.want)
		}
		for k, w := range c.want {
			if got[k] != w {
				t.Errorf("%s: %s is %+v; want %+v", c.name, k, got[k], w)
			}
		}
	}
}
