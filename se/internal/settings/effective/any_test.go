package effective

import (
	"errors"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
	"se/internal/testkit/wild"
)

// Any settings file: a key that is set is read back, the second set changes nothing, and with the key taken out no line of the person is
// gone.
func TestAnySettingsKeepTheirText(t *testing.T) {
	m := wild.New(8)
	for i := range 2500 {
		m.Begin()
		text := m.YAML()
		if m.IntN(2) == 0 {
			text += "learn:\n  x: 3\n"
		}
		text += m.YAML()
		broken := m.IntN(5) == 0
		if broken {
			text += m.Broken()
		}
		text = m.Form(text)
		module := []string{"", "learn"}[m.IntN(2)]
		set := func(b []byte) ([]byte, error) {
			return SetKey(b, module, "learn.x", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a: # b"})
		}
		one, err := set([]byte(text))
		if err != nil {
			if lost := (keep.Lost{}); !broken && (!errors.As(err, &lost) || strings.HasSuffix(text, "\n")) {
				t.Fatalf("text %d: %v\n%s", i, err, text)
			}
			continue
		}
		two, err := set(one)
		if err != nil || string(one) != string(two) || wild.Mixed(string(one)) {
			t.Fatalf("text %d: the second gives %v\n%s\nfrom\n%s", i, err, two, one)
		}
		none, err := Unset(one, module, "learn.x")
		if lost := (keep.Lost{}); errors.As(err, &lost) {
			continue // a comment behind the key would become a line of the text above it: nothing is written
		}
		for name, b := range map[string][]byte{"set": one, "unset": none} {
			if l, lost := wild.Lost(m.Said, string(b)); lost || err != nil {
				t.Fatalf("text %d, %s: %v\n%s\nbecomes\n%s\nwithout %q", i, name, err, text, b, l)
			}
		}
	}
}
