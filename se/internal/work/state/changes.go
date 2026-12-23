package state

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
)

// ChangesDir holds the change requests, a file for each: CR-4.md.
const ChangesDir = "docs/changes"

// ChangeFormat is the format of the file of a change request.
const ChangeFormat = "change/1"

// Now is the person's word that a change request goes in at once. The other word is the ID of the gate it waits for.
const Now = "now"

// Request is one change request (change/1): front matter, then the idea in the person's words. When is the person's word on
// when it goes in: Now, a gate, or "" with no answer yet.
type Request struct {
	ID, Enters, When, State, Reason string
	Changes                         []string
	Idea                            string
}

// Path is the file of the request.
func (c Request) Path() string { return RequestPath(c.ID) }

// RequestPath is the file of the change request id.
func RequestPath(id string) string { return ChangesDir + "/" + id + ".md" }

// Text is the file of the request.
func (c Request) Text() []byte {
	when, reason := "", ""
	if c.When != "" {
		when = "when: " + c.When + "\n"
	}
	if c.Reason != "" {
		reason = "reason: " + c.Reason + "\n"
	}
	return fmt.Appendf(nil, "---\nformat: %s\nid: %s\nenters: %s\n%schanges: [%s]\nstate: %s\n%s---\n\n%s\n",
		ChangeFormat, c.ID, c.Enters, when, strings.Join(c.Changes, ", "), c.State, reason, c.Idea)
}

// ParseRequest reads the text of the change request id. format is what its file says of its format.
func ParseRequest(id string, b []byte) (c Request, format string) {
	keys, body := FrontMatter(b)
	return Request{ID: id, Enters: keys["enters"], When: keys["when"], State: keys["state"], Reason: keys["reason"],
		Changes: List(keys["changes"]), Idea: strings.TrimSpace(body)}, keys["format"]
}

// IsRequest says whether p is the file of a change request.
func IsRequest(p string) bool { return path.Dir(p) == ChangesDir && path.Ext(p) == ".md" }

// OpenRequests gives the open change requests of the project, by their number. It skips a file of another format: another
// tool can write into the folder too.
func OpenRequests(f sio.Files) []Request {
	names, err := f.List(ChangesDir)
	if err != nil {
		return nil
	}
	var out []Request
	for _, n := range names {
		p := ChangesDir + "/" + path.Base(n)
		if !IsRequest(p) {
			continue
		}
		b, err := f.Read(p)
		if err != nil {
			continue
		}
		if c, format := ParseRequest(strings.TrimSuffix(path.Base(p), ".md"), b); format == ChangeFormat && c.State == "open" {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b Request) int { return RequestNumber(a.ID) - RequestNumber(b.ID) })
	return out
}

// RequestNumber gives the 4 of CR-4 or CR-4.md, 0 for another name.
func RequestNumber(name string) int {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, "CR-"), ".md"))
	if err != nil {
		return 0
	}
	return n
}

// NextGate gives the first gate that has not passed, from the step in work on; "" when no gate comes any more.
func (st States) NextGate(steps []Step) string {
	from := max(slices.IndexFunc(steps, func(s Step) bool { return s.ID == st.Next }), 0)
	if st.Next == "" {
		return ""
	}
	of := st.Gates(steps)
	for _, s := range steps[from:] {
		if s.Gate && of[s.ID] != GatePassed {
			return s.ID
		}
	}
	return ""
}

// Due gives the requests that wait for a gate which is open or passed, in the order of the process by the step they enter.
// A gate that the process does not have any more holds none back.
func (st States) Due(rs []Request, steps []Step) []Request {
	of := st.Gates(steps)
	place := func(r Request) int {
		return slices.IndexFunc(steps, func(s Step) bool { return s.ID == r.Enters || slices.Contains(s.RenamedFrom, r.Enters) })
	}
	var out []Request
	for _, r := range rs {
		if r.When != "" && r.When != Now && of[r.When] != GateNotReady {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b Request) int { return place(a) - place(b) })
	return out
}

// FrontMatter gives the keys of the front matter of a Markdown file ("key: value" lines between two "---" lines)
// and the text after it. A file with no front matter gives no keys and the whole text.
func FrontMatter(b []byte) (map[string]string, string) {
	keys := map[string]string{}
	f, ok := keep.Cut(b)
	if !ok {
		return keys, string(b)
	}
	for _, l := range strings.Split(keep.LF(f.Head), "\n") {
		if k, v, ok := KeyOf(l); ok {
			keys[k] = v
		}
	}
	return keys, keep.LF(f.Body)
}

// KeyOf gives the key and the value of a line of a front matter. An indented line belongs to the key above it: it is none.
func KeyOf(l string) (key, value string, ok bool) {
	key, value, ok = strings.Cut(l, ":")
	return strings.TrimSpace(key), strings.TrimSpace(value), ok && l[0] != ' ' && l[0] != '\t'
}

// List reads a front matter list, "[a, b]", as its items.
func List(v string) []string {
	out := []string{}
	for _, s := range strings.Split(strings.Trim(v, "[]"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
