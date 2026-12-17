// Package msg holds SE's message types: the 15 records of 6.3 that cross the hub (ch6/i2/contracts/contracts.cue,
// #types). An element depends on a record here, never on the element that writes it (MSG1 D1). The package holds
// records and their codec only; it has no code of any producer.
//
// The types are written by hand. TestFieldsMatchContracts keeps their fields equal to contracts.cue, and
// TestVersionsMatchContracts keeps their versions equal to contracts.json.
package msg

// Stamp is the head of every message: its type, its major version, and the hub's time and source (#Stamp). A
// message keeps `type` and `v` in its JSON body, so the body stands alone (MSG1 D2).
type Stamp struct {
	Type   string `json:"type"`
	V      int    `json:"v"`
	At     string `json:"at,omitempty"`
	Source string `json:"source,omitempty"`
}

// Stamped gives the stamp of a message.
func (s *Stamp) Stamped() *Stamp { return s }

// Session is a session event: start, resume, compaction or end.
type Session struct {
	Stamp
	Event   string `json:"event"`
	Session string `json:"session"`
	Role    string `json:"role"`
	Package string `json:"package,omitempty"`
	Harness string `json:"harness"`
}

// Action is an action an actor is about to take.
type Action struct {
	Stamp
	Actor string   `json:"actor"`
	Via   string   `json:"via"`
	Tool  string   `json:"tool"`
	Args  []string `json:"args"`
	Paths []string `json:"paths"`
	Act   string   `json:"act,omitempty"`
	Proof string   `json:"proof,omitempty"`
}

// Verdict allows an action, or refuses it with cause, expectation and remedy (Q5).
type Verdict struct {
	Stamp
	Allow       bool   `json:"allow"`
	Cause       string `json:"cause"`
	Expectation string `json:"expectation"`
	Remedy      string `json:"remedy"`
	Reason      string `json:"reason"`
	Guard       string `json:"guard,omitempty"`
	Override    string `json:"override,omitempty"`
}

// Request is a person's or an agent's request: a command, a question, a blessing, a yes or no, an override, a note.
type Request struct {
	Stamp
	Kind    string         `json:"kind"`
	Args    map[string]any `json:"args"`
	Actor   string         `json:"actor"`
	Proof   string         `json:"proof,omitempty"`
	Session string         `json:"session,omitempty"`
}

// Answer is the answer to a request, with whether the person is needed.
type Answer struct {
	Stamp
	Text        string   `json:"text"`
	NeedsPerson bool     `json:"needs_person"`
	Link        string   `json:"link,omitempty"`
	Choices     []string `json:"choices,omitempty"`
	Lines       []string `json:"lines,omitempty"`
}

// Finding is one finding with Q5's cause, expectation, remedy and link. It replaces api.Finding.
type Finding struct {
	Stamp
	ID          string `json:"id"`
	Rule        string `json:"rule"`
	Severity    string `json:"severity"`
	Path        string `json:"path,omitempty"`
	Line        int    `json:"line,omitempty"`
	Step        string `json:"step,omitempty"`
	Cause       string `json:"cause"`
	Expectation string `json:"expectation"`
	Remedy      string `json:"remedy"`
	Link        string `json:"link"`
}

// Item is an item read or written: its data fields and body, with its template version.
type Item struct {
	Stamp
	Path     string         `json:"path"`
	Template string         `json:"template"`
	Hash     string         `json:"hash"`
	Fields   map[string]any `json:"fields"`
	Body     string         `json:"body"`
}

// State is a derived state: the project status, the release status or the clock.
type State struct {
	Stamp
	Kind   string         `json:"kind"`
	Values map[string]any `json:"values"`
}

// Settings is one effective setting with its source. Was is the value before this change.
type Settings struct {
	Stamp
	Key    string `json:"key"`
	Value  any    `json:"value"`
	Origin string `json:"source"` // default, project or session; it takes the JSON field `source` from the stamp (Open 1)
	By     string `json:"by"`
	Why    string `json:"why,omitempty"`
	Was    any    `json:"was,omitempty"`
}

// Step is a resolved step or gate: guidance, tools, parameters and template versions.
type Step struct {
	Stamp
	ID         string            `json:"id"`
	Kind       string            `json:"kind"`
	State      string            `json:"state,omitempty"` // a gate's state; a step has none (WQ1.1)
	Guidance   []string          `json:"guidance"`
	Tools      []string          `json:"tools"`
	Parameters map[string]any    `json:"parameters"`
	Templates  map[string]string `json:"templates"`
	Inputs     []string          `json:"inputs,omitempty"`   // the ids of the steps it reads from (WQ1.1)
	Owns       []string          `json:"owns,omitempty"`     // its owned paths: files, or folders that end in /
	DefHash    string            `json:"def_hash,omitempty"` // the hash of its expanded definition (PS1.1)
	OpenPoints *int              `json:"open_points,omitempty"`
	Changes    []string          `json:"changes,omitempty"`
	Fixes      []string          `json:"fixes,omitempty"`
}

// Trace is the trace: links, orphans, suspects and clipped branches.
type Trace struct {
	Stamp
	Links    map[string][]string `json:"links"`
	Orphans  []string            `json:"orphans"`
	Suspects map[string][]string `json:"suspects"`
	Clipped  []string            `json:"clipped"`
}

// Result is a test result for its inputs.
type Result struct {
	Stamp
	Test        string   `json:"test"`
	Inputs      string   `json:"inputs"`
	Pass        bool     `json:"pass"`
	Duration    float64  `json:"duration"`
	GreenPoints []string `json:"green_points,omitempty"`
}

// Package is a work package and its state.
type Package struct {
	Stamp
	ID          string   `json:"id"`
	State       string   `json:"state"`
	Taker       string   `json:"taker,omitempty"`
	Issue       string   `json:"issue"`
	Branch      string   `json:"branch,omitempty"`
	OutputHash  string   `json:"output_hash,omitempty"`
	Since       string   `json:"since,omitempty"`
	Stream      string   `json:"stream,omitempty"`
	Reviewer    string   `json:"reviewer,omitempty"`
	SyncPoints  []string `json:"sync_points,omitempty"`
	GreenPoints []string `json:"green_points,omitempty"`
}

// Log is one log line: an operation, finding, override or note.
type Log struct {
	Stamp
	Session string `json:"session"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Step    string `json:"step,omitempty"`
	Tokens  *int   `json:"tokens,omitempty"`
}

// Note is a private note and its disposition; Op is an ask to a note store.
type Note struct {
	Stamp
	ID          string `json:"id"`
	Session     string `json:"session"`
	Step        string `json:"step,omitempty"`
	Path        string `json:"path,omitempty"`
	Text        string `json:"text,omitempty"`
	Disposition string `json:"disposition,omitempty"`
	Op          string `json:"op,omitempty"`
}

// Refusal is the hub's refusal of a request, and the error of a reader that cannot read a message (#Refusal, Q5).
type Refusal struct {
	Cause       string         `json:"cause"`
	Expectation string         `json:"expectation"`
	Remedy      string         `json:"remedy"`
	Link        string         `json:"link,omitempty"`
	Detail      map[string]any `json:"detail,omitempty"`
}

// Reply is the hub's reply to a request: an answer, or a refusal (#Reply). Exactly one of the two is set.
type Reply struct {
	Answer  any      `json:"answer,omitempty"`
	Refused *Refusal `json:"refused,omitempty"`
}
