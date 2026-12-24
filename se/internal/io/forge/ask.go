package forge

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	sio "se/internal/io/port"
)

// Asked reads an issue for the yes of the person. It sends no sign-in: the answer is what anybody sees, and it takes nothing from
// the calls that GitHub counts for the account of the person.
type Asked struct{ web *Web }

// Ask gives the reader at the address base: API, or a test server.
func Ask(base string, now func() time.Time) Asked {
	return Asked{&Web{Base: base, Now: now, Client: &http.Client{Timeout: 20 * time.Second}}}
}

var _ sio.Asker = Asked{}

// Open: see sio.Asker.
func (a Asked) Open(repo string) error {
	_, _, _, err := a.web.do(http.MethodGet, a.web.repoURL(repo, ""), nil, "")
	return err
}

// Issue: see sio.Asker.
func (a Asked) Issue(repo string, number int) (sio.AskedIssue, error) {
	var out sio.AskedIssue
	at := fmt.Sprintf("/issues/%d", number)
	b, _, _, err := a.web.do(http.MethodGet, a.web.repoURL(repo, at), nil, "")
	if err != nil {
		return out, err
	}
	var is struct {
		Number int
		Body   string
	}
	if err := json.Unmarshal(b, &is); err != nil || is.Number != number {
		return out, fmt.Errorf("GitHub gave no issue #%d (%v)", number, err)
	}
	out.Body = is.Body
	pages, err := a.web.list(a.web.repoURL(repo, at+"/comments?per_page=100"))
	if err != nil {
		return out, err
	}
	for _, p := range pages {
		var cs []json.RawMessage
		if err := json.Unmarshal(p, &cs); err != nil {
			return out, fmt.Errorf("the comments of issue #%d cannot be read: %w", number, err)
		}
		out.Comments = append(out.Comments, cs...)
	}
	return out, nil
}
