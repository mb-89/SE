package api

import (
	"bytes"
	"errors"
	"io"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
)

// YAML reads SE's own YAML file path (ST1.9): a strict decode into v, where an unknown key is an error, then the
// format line, its top key `format`, checked against want (Format). A file that does not decode is Unreadable
// with the line YAML names.
func YAML(path, want string, b []byte, v any) error {
	var top struct {
		Format string `yaml:"format"`
	}
	if err := yaml.Unmarshal(b, &top); err != nil {
		return Unreadable{path, want, phrase.YAMLCause(err)}
	}
	if err := Format(path, top.Format, want); err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return Unreadable{path, want, phrase.YAMLCause(err)}
	}
	return nil
}
