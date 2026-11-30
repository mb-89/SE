// Package hosts reads SE's host table, scripts/hosts.sh, as scripts/hosts.py
// does: an environment and a hook payload in; the host, the clouds, the
// project and the payload in snake_case out. hosts.sh owns the table, one line
// `SE_<NAME>=(<entry> ...)` per table; nothing here reads the process's own
// environment, every caller passes it.
package hosts

import (
	"os"
	"regexp"
	"strings"
)

// Table is every `SE_<NAME>=(...)` line of the host table, by name.
type Table map[string][]string

// Lookup is an environment's lookup, os.LookupEnv's shape.
type Lookup func(string) (string, bool)

var line = regexp.MustCompile(`(?m)^(SE_[A-Z_]+)=\((.*)\)\r?$`)

// Read reads the host table at path, scripts/hosts.sh of an SE checkout.
func Read(path string) (Table, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(data)), nil
}

// Parse reads the table's lines from the text of hosts.sh.
func Parse(text string) Table {
	t := Table{}
	for _, m := range line.FindAllStringSubmatch(text, -1) {
		t[m[1]] = strings.Fields(m[2])
	}
	return t
}

// Mark is one entry of a mark table: its host or cloud, the variable it
// reads, and the value it wants (Set false: set and not empty).
type Mark struct {
	Owner, Variable, Value string
	Set                    bool
}

// Marks is the mark table name, SE_HOST_MARKS or SE_CLOUD_MARKS: each entry
// `<owner>:<variable>` or `<owner>:<variable>=<value>`.
func (t Table) Marks(name string) []Mark {
	var marks []Mark
	for _, entry := range t[name] {
		owner, mark, _ := strings.Cut(entry, ":")
		variable, value, equals := strings.Cut(mark, "=")
		marks = append(marks, Mark{Owner: owner, Variable: variable, Value: value, Set: equals})
	}
	return marks
}

// Marked is each owner of the mark table name whose mark lookup carries, in
// the table's order, once: its value in any case, or its variable set and
// not empty.
func (t Table) Marked(name string, lookup Lookup) []string {
	var found []string
	seen := map[string]bool{}
	for _, m := range t.Marks(name) {
		given, _ := lookup(m.Variable)
		if (m.Set && strings.EqualFold(given, m.Value) || !m.Set && given != "") && !seen[m.Owner] {
			seen[m.Owner] = true
			found = append(found, m.Owner)
		}
	}
	return found
}

// Payload is a hook payload's text in snake_case whatever host wrote it, and
// the host: each camelCase field of SE_PAYLOAD_KEYS renamed where the text
// holds it as a key (`"<camelCase>"`), which makes it Copilot's; the
// variable SE_HOOK_HOSTS names set to copilot, as Copilot's hook file sets
// it, makes it Copilot's too; else the host is claude. Every other byte
// stays as the host wrote it.
func (t Table) Payload(text string, lookup Lookup) (string, string) {
	host := "claude"
	for _, pair := range t["SE_PAYLOAD_KEYS"] {
		camel, snake, _ := strings.Cut(pair, ":")
		if strings.Contains(text, `"`+camel+`"`) {
			text = strings.ReplaceAll(text, `"`+camel+`"`, `"`+snake+`"`)
			host = "copilot"
		}
	}
	if named := t["SE_HOOK_HOSTS"]; len(named) > 0 {
		if v, _ := lookup(named[0]); v == "copilot" {
			host = "copilot"
		}
	}
	return text, host
}

// Where a hook's project came from (Project).
const (
	FromVariable = "variable"
	FromCwd      = "cwd"
	FromPwd      = "pwd"
)

// Project is the project of a hook, and where it came from: the first of
// SE_PROJECT_VARIABLES that is set and not empty, else the payload's cwd,
// else the working directory.
func (t Table) Project(lookup Lookup, cwd, pwd string) (string, string) {
	for _, name := range t["SE_PROJECT_VARIABLES"] {
		if v, _ := lookup(name); v != "" {
			return v, FromVariable
		}
	}
	if cwd != "" {
		return cwd, FromCwd
	}
	return pwd, FromPwd
}

// PayloadHost is the field a Copilot Stop's payload gets, SE_PAYLOAD_HOST's
// one entry, `"<field>":"copilot"`: kern hands the payload on as it is, so
// the delivery check knows the host in whichever process judges it.
func (t Table) PayloadHost() string {
	if f := t["SE_PAYLOAD_HOST"]; len(f) > 0 {
		return f[0]
	}
	return ""
}

// Host is the host of a hook payload already parsed, by its fields, as hosts.py `payload_host`
// says it: copilot where it holds a camelCase field of SE_PAYLOAD_KEYS, or the host field
// (PayloadHost) the session hook adds naming copilot; else claude.
func (t Table) Host(fields map[string]any) string {
	for _, pair := range t["SE_PAYLOAD_KEYS"] {
		camel, _, _ := strings.Cut(pair, ":")
		if _, ok := fields[camel]; ok {
			return "copilot"
		}
	}
	if field := t.PayloadHost(); field != "" && fields[field] == "copilot" {
		return "copilot"
	}
	return "claude"
}
