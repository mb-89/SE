package api

import (
	"errors"
	"strings"
	"testing"
)

// T6 (ST1.9 D1): the one reader of SE's own YAML files: a strict decode, then the format line.
func TestYAMLReader(t *testing.T) {
	var v struct {
		Format string `yaml:"format"`
		Name   string `yaml:"name"`
	}
	if err := YAML("f.yaml", "x/1", []byte("format: x/1\nname: a\n"), &v); err != nil || v.Name != "a" {
		t.Fatalf("%v %+v", err, v)
	}
	var nw Newer
	if err := YAML("f.yaml", "x/1", []byte("format: x/2\n"), &v); !errors.As(err, &nw) {
		t.Errorf("newer: %v", err)
	}
	var u Unreadable
	for text, cause := range map[string]string{"name: a\n": "no format line", "format: y/1\n": `"y/1" is not x/1`,
		"format: x/1\nother: 1\n": "line 2", "format: [\n": "line",
		"format: x/1\nother: 1\nname: [a]\n": "line 2: the field other is not known here; line 3: the seq does not fit here",
		"\"a`b\"\n":                          "line 1: the str `a`b` does not fit here",
		"some words\n":                       "line 1: the str `some words` does not fit here"} {
		err := YAML("f.yaml", "x/1", []byte(text), &v)
		if !errors.As(err, &u) || u.Path != "f.yaml" || u.Format != "x/1" || !strings.Contains(u.Cause, cause) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
