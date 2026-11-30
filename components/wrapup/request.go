package wrapup

import (
	"encoding/json"
	"fmt"
	"regexp"

	"se/components/template"
)

// asked are the titles of the sessions a retro asks for a field report at its start: SE's
// (`SE`) and each integrator's (`SE/<project>/integrator[/<area>]`), as session-title names them
// (the work model's Visible sessions).
var asked = regexp.MustCompile(`^SE(/[^/]+/integrator(/.*)?)?$`)

// Session is one session of the host's list, as its list_sessions answers it.
type Session struct {
	ID     string `json:"id"`
	Alt    string `json:"session_id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Bucket string `json:"status_bucket"`
}

func (s Session) id() string {
	if s.ID != "" {
		return s.ID
	}
	return s.Alt
}

// live is a session that still runs: not archived, and not completed or failed.
func (s Session) live() bool {
	switch s.Status {
	case "archived", "completed", "failed":
		return false
	}
	switch s.Bucket {
	case "completed", "failed":
		return false
	}
	return true
}

// Sessions reads the host's list_sessions answer: a list of sessions, or an object holding one
// under `sessions` or `data`.
func Sessions(data []byte) ([]Session, error) {
	var list []Session
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	var held struct {
		Sessions []Session `json:"sessions"`
		Data     []Session `json:"data"`
	}
	if err := json.Unmarshal(data, &held); err != nil {
		return nil, fmt.Errorf("the session list is no list_sessions answer: %w", err)
	}
	return append(held.Sessions, held.Data...), nil
}

// Step is one call the session makes with its host's tools.
type Step struct {
	Tool  string         `json:"tool"`
	Input map[string]any `json:"input"`
}

// Requests are the messages a retro sends at its start (the template report-request): one to
// each live SE and integrator session of the list but the retro's own, each to write a field
// report with `se report` and keep working; no cleanup runs.
func (e Env) Requests(sessions []Session, retro string) ([]Step, error) {
	c, err := e.catalog()
	if err != nil {
		return nil, err
	}
	t, ok := c["report-request"]
	if !ok {
		return nil, fmt.Errorf("SE's checkout %s holds no template report-request", e.SE)
	}
	var values template.Object
	values.Set("retro", retro)
	message, err := template.RenderFields(t, values)
	if err != nil {
		return nil, err
	}
	var steps []Step
	for _, s := range sessions {
		if s.id() == "" || s.id() == e.Session || !s.live() || !asked.MatchString(s.Title) {
			continue
		}
		steps = append(steps, Step{Tool: "send_message", Input: map[string]any{
			"session_id": s.id(), "message": message[:len(message)-1]}})
	}
	return steps, nil
}
