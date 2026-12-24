package notes

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The names and the setting of the store choice (LN1.2).
const (
	ArtifactName = "notes/artifact"
	SessionsName = "session/events"
	StoreSetting = "notes.store" // "shared" (default) or "local": the project keeps its notes local (S6)
	SettingsName = "settings/effective"
)

// Shared is the store choice of LN1.2: each note is kept in notes/local first, then queued for the notes artifact
// (notes/artifact, AB7). A note moves when the artifact holds it: then its local copy is deleted. Until then the
// local copy is the source, and the note is moving.
type Shared struct {
	port  sio.HubPort
	moved func(session string) // tests: called after a session event moved the notes

	mu     sync.Mutex
	moving map[string]string    // id to session: notes whose local copy is the source
	quiet  map[string]bool      // sessions with no artifact tools: notes/artifact is not asked again (S-9)
	open   map[string]*msg.Note // each open note, without its text: a note that moved is no longer in notes/local
}

// NewShared gives the shared store on port. saved is the saved notes/open: each open note may still be local, so
// it is moving until the artifact is seen to hold it (S3).
func NewShared(port sio.HubPort, saved []msg.Message) *Shared {
	s := &Shared{port: port, moving: map[string]string{}, quiet: map[string]bool{}, open: map[string]*msg.Note{}}
	for _, m := range saved {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			s.moving[n.ID] = n.Session
			s.open[n.ID] = &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path}
		}
	}
	return s
}

// Serve writes the saved notes/open, answers notes/add, and moves the notes at each session event, until stop.
func (s *Shared) Serve() (stop func(), err error) {
	if err := s.tell(); err != nil {
		return nil, err
	}
	stopAdd, err := s.port.Answer(AddName, s.Add)
	if err != nil {
		return nil, err
	}
	stopWatch, err := s.port.Watch(SessionsName, func(v sio.Value) {
		for _, m := range v.Messages {
			if e, ok := m.(*msg.Session); ok && e.Session != "" {
				s.Move(e.Session)
				if s.moved != nil {
					s.moved(e.Session)
				}
			}
		}
	})
	if err != nil {
		stopAdd()
		return nil, err
	}
	return func() { stopWatch(); stopAdd() }, nil
}

// Add answers one ask of notes/add: the note goes to notes/local, then to the artifact.
func (s *Shared) Add(ask msg.Message) ([]msg.Message, error) { return add(s.port, ask, s.Keep, s.tell) }

// tell writes notes/open: each open note, by id, never with its text.
func (s *Shared) tell() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ms := make([]msg.Message, 0, len(s.open))
	for _, id := range slices.Sorted(maps.Keys(s.open)) {
		ms = append(ms, s.open[id])
	}
	return s.port.Write(OpenName, ms...)
}

// List answers one ask of notes/list, for a person only (F54): each open note with its text from the artifact, else from notes/local, else without.
func (s *Shared) List(ask msg.Message) ([]msg.Message, error) {
	if err := personOnly(ask); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []msg.Message
	for _, id := range slices.Sorted(maps.Keys(s.open)) {
		n := *s.open[id]
		for _, name := range []string{ArtifactName, LocalName} {
			a, err := s.port.Call(name, &msg.Note{Op: "return", ID: id, Session: n.Session})
			if t := noteOf(a); err == nil && t != nil {
				n.Text = t.Text
				break
			}
		}
		out = append(out, &n)
	}
	return out, nil
}

// Close deletes the notes from the artifact and from notes/local, then from notes/open. A session with no artifact tools does not stop the
// local delete.
func (s *Shared) Close(done []Open) error {
	for _, n := range done { // unbatched: each store deletes one note per ask
		del := &msg.Note{Op: "delete", ID: n.ID, Session: n.Session}
		if _, err := s.port.Call(ArtifactName, del); err != nil && !msg.Is(err, errid.AgentArtifactNone) {
			return err
		}
		if _, err := s.port.Call(LocalName, del); err != nil {
			return err
		}
		s.mu.Lock()
		delete(s.open, n.ID)
		delete(s.moving, n.ID)
		s.mu.Unlock()
	}
	return s.tell()
}

// Keep keeps n in notes/local, then queues it for the notes artifact (S1). A refusal of notes/artifact does not
// fail the note: it stays local and says why (S7).
func (s *Shared) Keep(n *msg.Note) (where, why string, err error) {
	where = "locally"
	if err := keepLocal(s.port, n); err != nil {
		return "", "", err
	}
	out := s.optOut()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open[n.ID] = &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path}
	if out {
		return where, "kept locally: this project keeps notes local", nil
	}
	s.moving[n.ID] = n.Session
	if s.quiet[n.Session] {
		return where, "kept locally", nil
	}
	if _, err := s.port.Call(ArtifactName, &msg.Note{Op: "keep", ID: n.ID, Session: n.Session, Step: n.Step,
		Path: n.Path, Text: n.Text}); err != nil {
		return where, "kept locally: " + s.refused(n.Session, err), nil
	}
	return "locally, queued for the notes artifact", "", nil
}

// refused gives the reason of a refusal of notes/artifact, and marks a session with no artifact tools.
func (s *Shared) refused(session string, err error) string {
	cause := err.Error()
	if r, ok := err.(*msg.Refusal); ok {
		cause = r.Cause
	}
	if msg.Is(err, errid.AgentArtifactNone) {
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
	n := noteOf(a)
	if n == nil || strings.TrimSpace(n.Text) == "" {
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
