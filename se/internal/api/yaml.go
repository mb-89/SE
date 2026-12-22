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
		return Unreadable{path, want, yamlCause(err)}
	}
	if err := Format(path, top.Format, want); err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return Unreadable{path, want, yamlCause(err)}
	}
	return nil
}

var yamlPrefix = regexp.MustCompile(`^yaml: (unmarshal errors:\n\s*)?`)

// yamlCause is YAML's error with its "yaml:" prefix cut: "line 2: field other not found in type ...".
func yamlCause(err error) string { return yamlPrefix.ReplaceAllString(err.Error(), "") }
