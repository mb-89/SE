package registry

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"se/internal/msg"
)

// OldToolsTemplate is the template of the list of old tools.
const OldToolsTemplate = "old-tools/1"

// OldTool is one tool of iteration 1 and what became of it (RG1.1): ported as registered tools, kept outside the
// registry, or dropped, each with its reason.
type OldTool struct {
	Name   string   `yaml:"name"`
	From   string   `yaml:"from"` // "se1 registry" or "script"
	Fate   string   `yaml:"fate"` // "ported", "kept" or "dropped"
	As     []string `yaml:"as,omitempty"`
	Reason string   `yaml:"reason"`
}

// oldTools is the list of the old tools built into SE.
//
//go:embed old-tools.yaml
var oldTools string

const oldToolsPath = "se/internal/registry/old-tools.yaml"

// ParseOldTools reads a list of old tools strictly: an unknown field, a wrong template, an unknown source or fate, a
// ported tool without the tools it became and a tool without a reason are refused.
func ParseOldTools(data []byte) ([]OldTool, error) {
	var file struct {
		Template string    `yaml:"template"`
		Tools    []OldTool `yaml:"tools"`
	}
	refuse := func(cause string) error {
		return &msg.Refusal{Cause: oldToolsPath + ": " + cause,
			Expectation: "a list of template " + OldToolsTemplate + " as se/internal/registry/oldtools.go describes it",
			Remedy:      "correct the entry the cause names"}
	}
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return nil, refuse(err.Error())
	}
	var errs []error
	if file.Template != OldToolsTemplate {
		errs = append(errs, refuse(fmt.Sprintf("the template is %q, want %q", file.Template, OldToolsTemplate)))
	}
	for i, t := range file.Tools {
		at := fmt.Sprintf("tools[%d] (%s): ", i, t.Name)
		switch {
		case t.Name == "":
			errs = append(errs, refuse(at+"no name"))
		case t.From != "se1 registry" && t.From != "script":
			errs = append(errs, refuse(at+fmt.Sprintf("the source %q is not se1 registry or script", t.From)))
		case t.Fate != "ported" && t.Fate != "kept" && t.Fate != "dropped":
			errs = append(errs, refuse(at+fmt.Sprintf("the fate %q is not ported, kept or dropped", t.Fate)))
		case t.Fate == "ported" && len(t.As) == 0:
			errs = append(errs, refuse(at+"a ported tool names no tool in as"))
		case t.Fate != "ported" && len(t.As) > 0:
			errs = append(errs, refuse(at+"only a ported tool names tools in as"))
		case strings.TrimSpace(t.Reason) == "":
			errs = append(errs, refuse(at+"no reason"))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return file.Tools, nil
}

// OldTools gives the old tools built into SE.
func OldTools() ([]OldTool, error) { return ParseOldTools([]byte(oldTools)) }
