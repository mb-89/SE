package private

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// instance is the instance of wiring.yaml whose caller ports the door holds.
const instance = "learn"

// sent decodes the one ask the door sent on name.
func sent(t *testing.T, h *fakehub.Hub, name string) *msg.Request {
	t.Helper()
	made := h.Made()
	if len(made) != 1 || made[0].Name != name {
		t.Fatalf("calls: %+v; want one of %s", made, name)
	}
	m, err := msg.Decode(made[0].Ask)
	if err != nil {
		t.Fatalf("the ask: %v", err)
	}
	return m.(*msg.Request)
}

// onlyKeys fails for an arg outside the keys of assume.
func onlyKeys(t *testing.T, args map[string]any, keys ...string) {
	t.Helper()
	for k := range args {
		if !strings.Contains(" "+strings.Join(keys, " ")+" ", " "+k+" ") {
			t.Errorf("the arg %s is outside assume (%v)", k, keys)
		}
	}
}

// C1, items/put: the ask meets assume: source learn, a path under docs/findings/ or docs/retro/, args path,
// template, fields and body.
func TestContractPutSendsWithinAssume(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "items/put", Reply: fieldReportReply()})
	d := Door{Port: h.Port(), List: Public(), Actor: "worker", Session: "w-12"}
	if _, err := d.Put("docs/findings/field-report-WP-12.md", "finding", map[string]any{"package": "WP-12"},
		"the rig needs a second sensor"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	a := sent(t, h, "items/put")
	onlyKeys(t, a.Args, "path", "template", "fields", "body")
	if a.Source != "learn" || !strings.HasPrefix(a.Args["path"].(string), "docs/findings/") {
		t.Errorf("the ask: source %q, path %v", a.Source, a.Args["path"])
	}
	kit.Sends(t, a, "request/a-field-report-without-an-issue.yaml")
	h.Done()
}

// C2, items/put: the answer of example "a field report without an issue" does not fail the caller.
func TestContractPutTakesTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "items/put", Reply: fieldReportReply()})
	d := Door{Port: h.Port(), List: Public(), Actor: "worker", Session: "w-12"}
	it, err := d.Put("docs/findings/field-report-WP-12.md", "finding", map[string]any{"package": "WP-12"},
		"the rig needs a second sensor")
	if err != nil || it.Path != "docs/findings/field-report-WP-12.md" || !strings.HasPrefix(it.Template, "finding") {
		t.Errorf("Put: %+v %v", it, err)
	}
	h.Done()
}

// C3, items/put: the refusal of error case "a path the caller does not own" reaches the caller unchanged (Q5).
func TestContractPutPassesOnTheRefusal(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "items/put", Reply: json.RawMessage(`{"refused": {"cause": "learn does not own ` +
		`docs/requirements/F12.md", "expectation": "a caller writes only the paths it owns", "remedy": "write the ` +
		`field report under docs/findings/"}}`)})
	d := Door{Port: h.Port(), List: Public(), Actor: "worker", Session: "w-12"}
	_, err := d.Put("docs/requirements/F12.md", "requirement", map[string]any{}, "")
	r := kit.Refused(t, err)
	if r != nil && (r.Cause != "learn does not own docs/requirements/F12.md" ||
		r.Expectation != "a caller writes only the paths it owns" || r.Remedy != "write the field report under docs/findings/") {
		t.Errorf("the refusal changed: %+v", r)
	}
	h.Done()
}

// C4, items/put: the answer of error case "an answer the template does not allow" does not fail the caller.
func TestContractPutTakesTheFindingAnswer(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "items/put", Reply: json.RawMessage(`{"answer": {"type": "item", "v": 1, ` +
		`"path": "docs/review/gate-6.md", "template": "review/1", "hash": "c3", "fields": {"F12": "maybe"}, "body": ""}}`)})
	d := Door{Port: h.Port(), List: Public(), Actor: "worker", Session: "w-12"}
	it, err := d.Put("docs/findings/field-report-WP-12.md", "finding", map[string]any{}, "")
	if err != nil || it.Path != "docs/review/gate-6.md" {
		t.Errorf("Put: %+v %v", it, err)
	}
	h.Done()
}

// C5, person/ask: the ask meets assume: args question and choices, texts.
func TestContractAskSendsWithinAssume(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "person/ask", Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": "yes", "needs_person": false}}`)})
	d := Door{Port: h.Port(), List: Public(), Actor: "agent", Session: "s-41"}
	if _, err := d.Ask("Build the tool of proposal 2?", []string{"yes", "no"}); err != nil {
		t.Fatalf("Ask: %v", err)
	}
	a := sent(t, h, "person/ask")
	onlyKeys(t, a.Args, "question", "choices")
	if q, ok := a.Args["question"].(string); !ok || q == "" {
		t.Errorf("the question: %v", a.Args["question"])
	}
	kit.Sends(t, a, "request/the-retro-asks-before-it-builds-a-tool.yaml")
	h.Done()
}

// C6, person/ask: the answer of example "the retro asks before it builds a tool" does not fail the caller.
func TestContractAskTakesTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "person/ask", Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": "yes", "needs_person": false}}`)})
	d := Door{Port: h.Port(), List: Public(), Actor: "agent", Session: "s-41"}
	a, err := d.Ask("Build the tool of proposal 2?", []string{"yes", "no"})
	if err != nil || a.Text != "yes" {
		t.Errorf("Ask: %+v %v", a, err)
	}
	h.Done()
}

// C7, programs/run: the ask meets assume: args program (one of the list) and args.
func TestContractRunSendsWithinAssume(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "programs/run", Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": "", "needs_person": false}}`)})
	d := Door{Port: h.Port(), List: Public(), Actor: "agent", Session: "s-41"}
	if _, err := d.Run("vale", []string{"docs/plan.md"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	a := sent(t, h, "programs/run")
	onlyKeys(t, a.Args, "program", "args")
	if p := a.Args["program"]; p != "go" && p != "vale" && p != "git-cliff" && p != "jj" {
		t.Errorf("the program %v is outside assume", p)
	}
	kit.Sends(t, a, "request/vale-on-the-changed-prose.yaml")
	h.Done()
}

// C8, programs/run: the answer of example "vale on the changed prose" does not fail the caller.
func TestContractRunTakesTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "programs/run", Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": "docs/plan.md:3:1 warning", "needs_person": false}}`)})
	d := Door{Port: h.Port(), List: Public(), Actor: "agent", Session: "s-41"}
	a, err := d.Run("vale", []string{"docs/plan.md"})
	if err != nil || a.Text != "docs/plan.md:3:1 warning" {
		t.Errorf("Run: %+v %v", a, err)
	}
	h.Done()
}

// C9, settings/effective: no writer answers; the reader gets the default, not provided, and does not fail.
func TestContractSettingsReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("settings/effective")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	c, err := FromSettings(v)
	if err != nil || c.List != DefaultList {
		t.Errorf("FromSettings on the default: %+v %v; want the list %s", c, err, DefaultList)
	}
	h.Done()
}

// C10, settings/effective: the reader takes example "a session setting" (MSG1 Expects).
func TestContractSettingsReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given("settings/effective", "settings/a-session-setting.yaml")
	v, err := h.Port().Read("settings/effective")
	if err != nil || !v.Provided {
		t.Fatalf("Read: %+v %v", v, err)
	}
	if c, err := FromSettings(v); err != nil || c.List != DefaultList {
		t.Errorf("FromSettings: %+v %v", c, err)
	}
	kit.Expects(t, func(m msg.Message) error {
		_, err := FromSettings(sio.Value{Name: "settings/effective", Messages: []msg.Message{m}, Provided: true})
		return err
	}, "settings/a-session-setting.yaml", "key", "value")
	h.Done()
}

// C11, settings/effective: the example message with v: 2 is refused with Q5.
func TestContractSettingsRefusesNewer(t *testing.T) {
	_, err := ReadSettingsRaw(kit.Newer(t, "settings/a-session-setting.yaml"))
	kit.Refused(t, err)
}

// The key private.list sets the path of the private list.
func TestSettingsSetTheList(t *testing.T) {
	v := sio.Value{Name: "settings/effective", Provided: true, Messages: []msg.Message{
		&msg.Settings{Key: "finding.no-example", Value: "warn", Origin: "session", By: "person"},
		&msg.Settings{Key: KeyList, Value: "/elsewhere/private.local", Origin: "project", By: "person"},
	}}
	if c, err := FromSettings(v); err != nil || c.List != "/elsewhere/private.local" {
		t.Errorf("FromSettings: %+v %v", c, err)
	}
}
