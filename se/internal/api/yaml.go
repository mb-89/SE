package api

import (
	"bytes"
	"errors"
	"io"
	"regexp"

	"go.yaml.in/yaml/v3"
)

// YAML reads SE's own YAML file path (ST1.9): a strict decode into v, where an unknown key is an error, then the
// format line, its top key `format`, checked against want (Format). A file that does not decode is Unreadable
// with the line YAML names.
func YAML(path, want string, b []byte, v any) error {
	var top struct {
		Format string `yaml:"format"`
	}
	if err := yaml.Unmarshal(b, &top); err != nil {
		return Unreadable{path, want, YAMLCause(err)}
	}
	if err := Format(path, top.Format, want); err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return Unreadable{path, want, YAMLCause(err)}
	}
	return nil
}

var (
	yamlPrefix  = regexp.MustCompile(`^yaml: (unmarshal errors:\n)?\s*`)
	yamlUnknown = regexp.MustCompile(`field (\S+) not found in type .*`)
	yamlUnfit   = regexp.MustCompile("cannot unmarshal !!(\\w+)((?s: `.*?`)?) into .*")
	yamlBreak   = regexp.MustCompile(`\n\s*`)
)

// YAMLCause gives YAML's error as one line without a Go type: "line 2: the field other is not known here". An answer
// shows the first line of a cause, and YAML names the place after it.
func YAMLCause(err error) string {
	s := yamlPrefix.ReplaceAllString(err.Error(), "")
	s = yamlUnknown.ReplaceAllString(s, "the field $1 is not known here")
	s = yamlUnfit.ReplaceAllString(s, "the $1$2 does not fit here")
	return yamlBreak.ReplaceAllString(s, "; ")
}
