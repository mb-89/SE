package private

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// This file carries in an action the texts of a tool that writes them to another computer (line.SendsTexts).

// TextMark begins an argument of an action that is a text of a tool: "text body=...". The log does not keep it.
const TextMark = "text "

// Texts gives the input of a tool that sends texts as arguments of its action, sorted by name: "text <name>=<value>".
func Texts(input json.RawMessage) []string {
	var v any
	if json.Unmarshal(input, &v) != nil {
		return nil
	}
	var out []string
	var walk func(name string, v any)
	walk = func(name string, v any) {
		switch x := v.(type) {
		case string:
			out = append(out, TextMark+name+"="+x)
		case []any:
			for i, e := range x {
				walk(fmt.Sprintf("%s.%d", name, i), e)
			}
		case map[string]any:
			for k, e := range x {
				walk(strings.TrimPrefix(name+"."+k, "."), e)
			}
		}
	}
	walk("", v)
	slices.Sort(out)
	return out
}
