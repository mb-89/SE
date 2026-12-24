// Package phrase has the words that many modules say in the same way: the address of the cockpit and of the source, and the
// error of a YAML file in one line.
package phrase

import "regexp"

// Cockpit is the address of the cockpit: se-flow's dev page (the person, 21 Dec). It stands here alone; a manifest writes
// {cockpit} for it.
const Cockpit = "https://mb-89.github.io/se-flow/dev/"

// Source is SE's own repository, where a link of its documentation leads.
const Source = "https://github.com/mb-89/SE"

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
