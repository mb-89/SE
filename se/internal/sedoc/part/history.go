package part

// The history of a document (SET1.1, D11): one snapshot for each write, in a file beside its home.

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/work/state"
)

// HistoryPath gives the history file of the home at p: <home without .md>.history.jsonl (D11).
func HistoryPath(p string) string { return strings.TrimSuffix(p, ".md") + state.HistorySuffix }

// Snapshot is one line of a document's history (D11).
type Snapshot struct {
	Hash     string `json:"hash"`
	Parent   string `json:"parent"`
	Template string `json:"template"`
	ID       string `json:"id"`
	State    string `json:"state"`
	Actor    string `json:"actor"`
	Cause    string `json:"cause"` // create, patch or edit
	At       string `json:"at"`
	Instance any    `json:"instance"`
}

// snapshot appends one line to the history of the home at p.
func (s *Documents) snapshot(p string, d sedoc.Doc, h, parent, actor, cause string) error {
	at := ""
	if s.Clock != nil {
		at = s.Clock.Now().UTC().Format(time.RFC3339)
	}
	line, err := json.Marshal(Snapshot{Hash: h, Parent: parent, Template: d.Template, ID: d.ID, State: d.State,
		Actor: actor, Cause: cause, At: at, Instance: d.Instance})
	if err != nil {
		return err
	}
	if err := s.Files.Append(HistoryPath(p), string(line), Owner); err != nil {
		return msg.Refuse(errid.DocWrite, "the history of "+p+" cannot be written: "+err.Error(),
			"SE keeps a snapshot of each write", "check the folder of "+p)
	}
	return nil
}

// last gives the last snapshot of the home at p, or nil.
func (s *Documents) last(p string) (*Snapshot, error) {
	b, err := s.Files.Read(HistoryPath(p))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var sn Snapshot
		if json.Unmarshal([]byte(lines[i]), &sn) == nil && sn.Hash != "" {
			return &sn, nil
		}
	}
	return nil, errors.New("no snapshot")
}
