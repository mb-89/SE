package effective

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

// An edit of one setting changes that setting and nothing else of the person's file: the comments, the order
// and the other keys stay, and the empty lines, wherever the key stands.
func TestAnEditChangesOneKey(t *testing.T) {
	const file = `# about this project
project.name: rig # its name
rule:
  # why this rule is off
  chk-031.on: false
  chk-035: {level: error}
rule.prc-016.level:
  value: warning
  why: a spike
  by: me
learn:
  x: 3
components:
  se:
    config:
      sentinel:
        a.b: 1
`
	one := func(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
	for _, c := range []struct {
		name string
		edit func() ([]byte, error)
		old  string // the part of the file that changes
		now  string
	}{
		{"a dotted key", func() ([]byte, error) { return SetKey([]byte(file), "", "project.name", one("arm")) }, "project.name: rig #", "project.name: arm #"},
		{"a dotted key in a map", func() ([]byte, error) { return SetKey([]byte(file), "", "rule.chk-031.on", one("maybe")) }, "chk-031.on: false", "chk-031.on: maybe"},
		{"a nested key", func() ([]byte, error) { return SetKey([]byte(file), "", "learn.x", one("four")) }, "x: 3", "x: four"},
		{"a value with its reason", func() ([]byte, error) { return SetKey([]byte(file), "", "rule.prc-016.level", one("block")) }, "value: warning", "value: block"},
		{"a new key of a map", func() ([]byte, error) { return SetKey([]byte(file), "", "learn.y.z", one("new")) }, "  x: 3\n", "  x: 3\n  y.z: new\n"},
		{"a key of a module", func() ([]byte, error) { return SetKey([]byte(file), "sentinel", "c.d", one("new")) }, "        a.b: 1\n", "        a.b: 1\n        c.d: new\n"},
		{"a key of a module that stood at the top", func() ([]byte, error) { return SetKey([]byte(file+"c.d: old\n"), "sentinel", "c.d", one("new")) }, "        a.b: 1\n", "        a.b: 1\n        c.d: new\n"},
		{"the first key of a module", func() ([]byte, error) { return SetKey([]byte(file), "learn", "c.d", one("new")) }, "        a.b: 1\n", "        a.b: 1\n      learn:\n        c.d: new\n"},
		{"a key taken out", func() ([]byte, error) { return Unset([]byte(file), "", "learn.x") }, "learn:\n  x: 3\n", ""},
		{"a dotted key taken out", func() ([]byte, error) { return Unset([]byte(file), "", "rule.chk-035") }, "  chk-035: {level: error}\n", ""},
		{"a key that is not there taken out", func() ([]byte, error) { return Unset([]byte(file), "", "rule.chk-036") }, "", ""},
	} {
		want := file
		if c.old != "" {
			i := len(want) - len(c.old)
			for ; i >= 0 && want[i:i+len(c.old)] != c.old; i-- {
			}
			want = want[:i] + c.now + want[i+len(c.old):]
		}
		if got, err := c.edit(); err != nil || string(got) != want {
			t.Errorf("%s: %v\n%s\nwant\n%s", c.name, err, got, want)
		}
	}
	if got, err := Unset([]byte("a: 1\n"), "", "a"); err != nil || len(got) != 0 {
		t.Errorf("the last key taken out: %q; want an empty file", got)
	}
}

// A file that is no map, or that does not read, holds something of the person: no edit writes over it.
func TestAFileThatIsNoMapStays(t *testing.T) {
	for _, file := range []string{"- a\n- b\n", "words\n", "a: [1\n", "a: 1\na: 2\n"} {
		if got, err := SetKey([]byte(file), "", "b", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x"}); err == nil {
			t.Errorf("%q became %q; want a refusal", file, got)
		}
	}
}
