package settings

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

// An edit of one setting changes that setting and nothing else of the person's file: the comments, the order
// and the other keys stay, wherever the key stands. Only empty lines go: the YAML library keeps none.
func TestAnEditChangesOneKey(t *testing.T) {
	const file = `# about this project
project.name: rig # its name
rule:
  # why this rule is off
  chk-031.on: false
  chk-035: {level: error}
guard.git.force-push:
  value: warn
  why: a spike
  by: me
learn:
  x: 3
components:
  se:
    config:
      checks:
        a.b: 1
`
	one := func(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
	for _, c := range []struct {
		name string
		edit func() []byte
		old  string // the part of the file that changes
		now  string
	}{
		{"a dotted key", func() []byte { return SetKey([]byte(file), "", "project.name", one("arm")) }, "project.name: rig #", "project.name: arm #"},
		{"a dotted key in a map", func() []byte { return SetKey([]byte(file), "", "rule.chk-031.on", one("maybe")) }, "chk-031.on: false", "chk-031.on: maybe"},
		{"a nested key", func() []byte { return SetKey([]byte(file), "", "learn.x", one("four")) }, "x: 3", "x: four"},
		{"a value with its reason", func() []byte { return SetKey([]byte(file), "", "guard.git.force-push", one("deny")) }, "value: warn", "value: deny"},
		{"a new key of a map", func() []byte { return SetKey([]byte(file), "", "learn.y.z", one("new")) }, "  x: 3\n", "  x: 3\n  y.z: new\n"},
		{"a key of a module", func() []byte { return SetKey([]byte(file), "checks", "c.d", one("new")) }, "        a.b: 1\n", "        a.b: 1\n        c.d: new\n"},
		{"a key of a module that stood at the top", func() []byte { return SetKey([]byte(file+"c.d: old\n"), "checks", "c.d", one("new")) }, "        a.b: 1\n", "        a.b: 1\n        c.d: new\n"},
		{"the first key of a module", func() []byte { return SetKey([]byte(file), "learn", "c.d", one("new")) }, "        a.b: 1\n", "        a.b: 1\n      learn:\n        c.d: new\n"},
		{"a key taken out", func() []byte { return Unset([]byte(file), "learn.x") }, "learn:\n  x: 3\n", "learn: {}\n"},
		{"a dotted key taken out", func() []byte { return Unset([]byte(file), "rule.chk-035") }, "  chk-035: {level: error}\n", ""},
		{"a key that is not there taken out", func() []byte { return Unset([]byte(file), "rule.chk-036") }, "", ""},
	} {
		want := file
		if c.old != "" {
			i := len(want) - len(c.old)
			for ; i >= 0 && want[i:i+len(c.old)] != c.old; i-- {
			}
			want = want[:i] + c.now + want[i+len(c.old):]
		}
		if got := string(c.edit()); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, got, want)
		}
	}
	if got := Unset([]byte("a: 1\n"), "a"); len(got) != 0 {
		t.Errorf("the last key taken out: %q; want an empty file", got)
	}
}
