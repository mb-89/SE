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
		base    string
	}{
		{"nothing", nil, nil, chat, map[string]Lowered{}, ""},
		{"the first of two", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), line("2", "agent", ProjectFile, key, `"warning"`, "")}, nil, "",
			map[string]Lowered{key: {"error", "agent", ProjectFile, 1}}, ""},
		{"the person last", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), line("2", "person", ProjectFile, key, `"warning"`, "")}, nil, "", map[string]Lowered{}, ""},
		{"after the person", []string{line("1", "person", ProjectFile, key, `"error"`, ""), line("2", "agent", ProjectFile, key, `"warning"`, "")}, nil, "",
			map[string]Lowered{key: {"warning", "agent", ProjectFile, 2}}, ""},
		{"a change that was not written", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), `{"void":1}`}, nil, "", map[string]Lowered{}, ""},
		{"two places", []string{line("1", "agent", ProjectFile, key, `"error"`, ""), line("2", "agent", ChatFile(chat), key, `"warning"`, "")}, nil, chat,
			map[string]Lowered{key: {"error", "agent", ProjectFile, 1}}, ""},
		{"another chat", []string{line("1", "agent", ChatFile("c2"), key, `"error"`, "")}, nil, chat, map[string]Lowered{}, ""},
		{"a chat, for a release", []string{line("1", "agent", ChatFile(chat), key, `"error"`, "")}, nil, "", map[string]Lowered{}, ""},
		{"by hand", []string{line("1", "hand", ProjectFile, other, `true`, "")}, nil, "", map[string]Lowered{other: {true, "hand", ProjectFile, 1}}, ""},
		{"no check", []string{line("1", "agent", ProjectFile, "process.size", `"full"`, "")}, nil, "", map[string]Lowered{}, ""},
		{"an entry of another machine", nil, map[string]Entry{key: {Value: "off", By: "agent", Was: "error"}, other: {Value: false, By: "person", Was: true}}, "",
			map[string]Lowered{key: {"error", "agent", ProjectFile, 0}}, ""},
		{"by hand, and the branch has another", nil, map[string]Entry{key: {Value: "info"}}, "", map[string]Lowered{key: {"error", "hand", ProjectFile, 0}}, key + ": error\n"},
		{"by hand, and the branch has none", nil, map[string]Entry{key: {Value: "info"}}, "", map[string]Lowered{key: {"error", "hand", ProjectFile, 0}}, "project:\n"},
		{"as the branch has it", nil, map[string]Entry{key: {Value: "info"}}, "", map[string]Lowered{}, key + ": info\n"},
		{"taken out", nil, nil, "", map[string]Lowered{key: {"error", "hand", ProjectFile, 0}}, key + ": error\n"},
		{"another value in the person's entry", nil, map[string]Entry{key: {Value: "info", By: "person", At: "T1"}}, "", map[string]Lowered{key: {"error", "hand", ProjectFile, 0}},
			key + ": {value: error, by: person, at: T1}\n"},
		{"the same, with the record", []string{line("1", "hand", ProjectFile, key, `"error"`, "")}, map[string]Entry{key: {Value: "info", By: "person", At: "T1"}}, "",
			map[string]Lowered{key: {"error", "hand", ProjectFile, 1}}, ""},
		{"by hand, then an agent", nil, map[string]Entry{key: {Value: "info", By: "agent", Was: "off"}}, "", map[string]Lowered{key: {"error", "hand", ProjectFile, 0}}, "project:\n"},
		{"the person's entry", nil, map[string]Entry{key: {Value: "info", By: "person"}}, "", map[string]Lowered{}, key + ": error\n"},
	} {
		f := files.NewFake(files.Rules{})
		if err := f.Seed(recordsFile, []byte(strings.Join(c.records, "\n")+"\n")); err != nil {
			t.Fatal(err)
		}
		got, err := BeforeAgents(f, c.chat, []map[string]Entry{c.entries}, base(c.base), func(string) any { return "error" })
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

// base gives the se.yaml of the branch; nil where there is none.
func base(text string) []byte {
	if text == "" {
		return nil
	}
	return []byte(text)
}

// An agent that changes its own change of a check keeps in the entry what stood before the first one, so a clone with no records knows
// it too. Any other setting says the value before.
func TestTheEntryKeepsWhatThePersonKnew(t *testing.T) {
	const check = "rule.chk-001.level"
	mine := Entry{Value: "warning", By: "agent", Was: "error"}
	for _, c := range []struct {
		before  Entry
		key, by string
		want    any
	}{{mine, check, "agent", "error"}, {mine, check, "person", "warning"}, {Entry{Value: "warning", By: "person", Was: "error"}, check, "agent", "warning"},
		{Entry{}, check, "agent", "warning"}, {mine, "tests.quiet", "agent", "warning"}} {
		if got := wasOf(c.before, c.key, c.by, "warning"); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

// A value that somebody wrote into the file of the chat has the one of the project before it.
func TestAValueByHandInTheChat(t *testing.T) {
	const key = "rule.chk-001.level"
	hand := map[string]Entry{key: {Value: "info"}}
	for _, c := range []struct {
		project map[string]Entry
		want    any
	}{{nil, "error"}, {map[string]Entry{key: {Value: "warning", By: "person"}}, "warning"}} {
		got, err := BeforeAgents(files.NewFake(files.Rules{}), "c1", []map[string]Entry{hand, c.project}, nil, func(string) any { return "error" })
		if err != nil || got[key] != (Lowered{c.want, "hand", ChatFile("c1"), 0}) {
			t.Errorf("%v: %+v %v", c.project, got, err)
		}
	}
}
