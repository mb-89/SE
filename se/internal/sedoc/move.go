package sedoc

// MoveName is the request that brings documents to the templates that SE has now (IN1.6): after another SE, no person edits a
// document by hand for it. The answers that a person gave stand in the document itself.
const MoveName = "doc/move"

// What happens to a document that moves.
const (
	MoveWhole = "whole" // every answer fits the template of now
	MoveDraft = "draft" // the template asks something that nobody answered: the document becomes a draft
	MoveStays = "stays" // an answer that is there does not fit any more, or a text of a person cannot stay: a person decides
)

// Move is a document whose template SE has in another form now.
type Move struct {
	Path   string `json:"path"`
	From   string `json:"from"` // its template now; "" for one that does not read
	To     string `json:"to"`   // the template that SE has
	Result string `json:"result"`
	Why    string `json:"why,omitempty"` // what is missing, or what does not fit
}

// Between gives the version of the template reference ref, and the one that SE has now; "" where SE does not know the template.
func (s *Service) Between(ref string) (version, now string) {
	mod, name, version := splitRef(ref)
	s.mu.Lock()
	defer s.mu.Unlock()
	return version, s.now(mod, name)
}
