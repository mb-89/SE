package notes

import (
	"maps"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names and the setting of the store choice (LN1.2).
const (
	ArtifactName = "notes/artifact"
	StoreSetting = "notes.store" // "shared" (default) or "local": the project keeps its notes local (S6)
	SettingsName = "settings/effective"
	noArtifacts  = "no artifacts here" // the cause of notes/artifact where the session has no artifact tools
)

// Shared is the store choice of LN1.2: each note is kept in notes/local first, then queued for the notes artifact
// (notes/artifact, AB7). A note moves when the artifact holds it: then its local copy is deleted. Until then the
// local copy is the source, and the note is moving.
type Shared struct {
	port  sio.HubPort
	local Local

	mu     sync.Mutex
	moving map[string]string // id to session: notes whose local copy is the source
	quiet  map[string]bool   // sessions with no artifact tools: notes/artifact is not asked again (S-9)
}

// NewShared gives the shared store on port. saved is the saved notes/open: each open note may still be local, so
// it is moving until the artifact is seen to hold it (S3).
func NewShared(port sio.HubPort, saved []msg.Message) *Shared {
	s := &Shared{port: port, local: Local{Port: port}, moving: map[string]string{}, quiet: map[string]bool{}}
	for _, m := range saved {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			s.moving[n.ID] = n.Session
		}
	}
	return s
}

// Adopt takes a note found in the local store as moving: its local copy is the source until the artifact holds it
// (LN1.6).
func (s *Shared) Adopt(id, session string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.moving[id]; !ok {
		s.moving[id] = session
	}
}

// Keep keeps n in notes/local, then queues it for the notes artifact (S1). A refusal of notes/artifact does not
// fail the note: it stays local and says why (S7).
func (s *Shared) Keep(n *msg.Note) (Kept, error) {
	k, err := s.local.Keep(n)
	if err != nil {
		return Kept{}, err
	}
	if s.optOut() {
		k.Why = "kept locally: this project keeps notes local"
		return k, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.moving[n.ID] = n.Session
	if s.quiet[n.Session] {
		k.Why = "kept locally"
		return k, nil
	}
	if _, err := s.port.Call(ArtifactName, &msg.Note{Op: "keep", ID: n.ID, Session: n.Session, Step: n.Step,
		Path: n.Path, Text: n.Text}); err != nil {
		k.Why = "kept locally: " + s.refused(n.Session, err)
		return k, nil
	}
	k.Where = "locally, queued for the notes artifact"
	return k, nil
}

// refused gives the reason of a refusal of notes/artifact, and marks a session with no artifact tools.
func (s *Shared) refused(session string, err error) string {
	cause := err.Error()
	if r, ok := err.(*msg.Refusal); ok {
		if cause = r.Cause; r.ID == sio.Unanswered { // no binding of the harness here
			cause = noArtifacts
		}
	}
	if cause == noArtifacts {
		s.quiet[session] = true
		return "no notes artifact here"
	}
	return "the artifact refused: " + cause
}

// Move moves the moving notes on a session event of session (S2, S4): a note that the artifact holds loses its
// local copy; a note that it does not hold is sent again. A session with no artifact tools, or a project that keeps
// its notes local, moves nothing.
func (s *Shared) Move(session string) {
	if s.optOut() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.quiet[session] {
		return
	}
	for _, id := range slices.Sorted(maps.Keys(s.moving)) {
		of := s.moving[id]
		if _, err := s.port.Call(ArtifactName, &msg.Note{Op: "return", ID: id, Session: of}); err == nil {
			if _, err := s.port.Call(LocalName, &msg.Note{Op: "delete", ID: id, Session: of}); err == nil {
				delete(s.moving, id)
			}
			continue
		}
		s.resend(id, of)
	}
}

// resend sends a moving note again from its local copy (S4). The artifact port turns a note it holds already into
// a stored note, so nothing is written twice (AB7 A5).
func (s *Shared) resend(id, session string) {
	a, err := s.port.Call(LocalName, &msg.Note{Op: "return", ID: id, Session: session})
	if err != nil {
		return
	}
	n, ok := answerOf(a).(*msg.Note)
	if !ok || strings.TrimSpace(n.Text) == "" {
		return
	}
	// A refusal leaves the note moving: with no session with artifact tools now, a later session moves it.
	_, _ = s.port.Call(ArtifactName, &msg.Note{Op: "keep", ID: id, Session: n.Session, Step: n.Step,
		Path: n.Path, Text: n.Text})
}

// Moving gives the ids of the notes whose local copy is still the source, sorted.
func (s *Shared) Moving() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.moving))
}

// optOut tells whether the project keeps its notes local: settings/effective holds notes.store local (S6).
func (s *Shared) optOut() bool {
	v, err := s.port.Read(SettingsName)
	if err != nil {
		return false
	}
	for _, m := range v.Messages {
		if st, ok := m.(*msg.Settings); ok && st.Key == StoreSetting {
			return st.Value == "local"
		}
	}
	return false
}
