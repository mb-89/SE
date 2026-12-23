// Package guidance is E3 Guidance.
package guidance

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
)

// owner writes the files of this package.
const owner = process.ModuleName

const (
	correctionsPath   = ".se/corrections.yaml"
	correctionsFormat = "corrections/1"
)

// Correct is `se correct "<words>"` (C08): it keeps the person's correction in .se/corrections.yaml. The same
// correction a second time is the DEC4 tripwire: it is not kept again, and the answer says so. Only in an SE
// project (C13). The check a correction becomes is derived from the words (a model's work): SE proposes none.
func Correct(x sio.IO, args []string) cli.Answer {
	words := strings.Join(strings.Fields(strings.Join(args, " ")), " ")
	switch {
	case state.Mode(x) != "SE":
		return state.Foreign(x, "SE keeps no corrections here", "")
	case words == "":
		return cli.Refuse(errid.CliUsage, "a correction needs the person's words", `se correct "<words>"`)
	}
	var a cli.Answer
	err := x.Files.Update(correctionsPath, owner, func(old []byte) ([]byte, error) {
		kept, err := corrections(old)
		if err != nil {
			return nil, err
		}
		top := 0
		for _, c := range kept {
			if same(c.Words, words) {
				a = cli.Result(c.ID + " already kept; " + checkOf(c)).Log("repeated=" + c.ID)
				return nil, nil
			}
			n, _ := strconv.Atoi(strings.TrimPrefix(c.ID, "c-"))
			top = max(top, n)
		}
		id := fmt.Sprintf("c-%03d", top+1)
		a = cli.Result("kept as " + id + "; proposed check: none (derive one from the words)")
		return appendCorrection(old, id, words)
	})
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot keep the correction ("+err.Error()+")", "check "+correctionsPath+" and run se correct again")
	}
	return a
}

// checkOf says what became of the check of a kept correction.
func checkOf(c correction) string {
	if c.Check == "" {
		return "it has no check yet"
	}
	return "its check is " + c.Check
}

// same says whether two corrections have the same words: letter case, blanks and the stop at the end do not count.
func same(a, b string) bool {
	norm := func(s string) string { return strings.Join(strings.Fields(strings.TrimRight(s, ".! ")), " ") }
	return strings.EqualFold(norm(a), norm(b))
}

// correction is one kept correction (C08) as the file keeps it: its id, the person's words and the check it became
// ("" for none yet). Other keys of an entry are allowed and kept.
type correction struct {
	ID    string         `yaml:"id"`
	Words string         `yaml:"words"`
	Check string         `yaml:"check"`
	Rest  map[string]any `yaml:",inline"`
}

// corrections reads .se/corrections.yaml (corrections/1, ST1.9): `format`, then `correction:`, a list of entries.
// No file: no corrections.
func corrections(b []byte) ([]correction, error) {
	if b == nil {
		return nil, nil
	}
	var file struct {
		Format     string       `yaml:"format"`
		Correction []correction `yaml:"correction"`
	}
	if err := api.YAML(correctionsPath, correctionsFormat, b, &file); err != nil {
		return nil, err
	}
	return file.Correction, nil
}

// appendCorrection adds the entry {id, words} at the end of the list `correction:` in the YAML tree of the file, so
// the person's comments and keys stay (ST1.9 D4). No file: a new one with its format line.
func appendCorrection(old []byte, id, words string) ([]byte, error) {
	if old == nil {
		old = []byte("format: " + correctionsFormat + "\n")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(old, &doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, api.Unreadable{Path: correctionsPath, Format: correctionsFormat, Cause: "not a YAML map"}
	}
	top := doc.Content[0]
	var list *yaml.Node
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "correction" {
			list = top.Content[i+1]
		}
	}
	if list == nil {
		list = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		top.Content = append(top.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "correction"}, list)
	}
	if list.Kind != yaml.SequenceNode {
		list.Kind, list.Tag, list.Value, list.Style = yaml.SequenceNode, "!!seq", "", 0
	}
	str := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v} }
	list.Content = append(list.Content, &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map",
		Content: []*yaml.Node{str("id"), str(id), str("words"), str(words)}})
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}
