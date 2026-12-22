package forge

import (
	"encoding/json"
	"errors"
	"net/http"
)

// Repo is a repository as GitHub names it after its creation (VC1.4).
type Repo struct {
	FullName string `json:"full_name"`
	CloneURL string `json:"clone_url"`
}

// CreateRepo makes a private, empty repository of the token's user: no README, no first commit, so the local
// branch main is the first history (VC1.4 N2). A taken name is *Error with status 422, a bad token 401.
func (d *Real) CreateRepo(name string) (Repo, error) {
	b, _, _, err := d.do(http.MethodPost, d.Base+"/user/repos", map[string]any{"name": name, "private": true, "auto_init": false}, "")
	if err != nil {
		return Repo{}, err
	}
	var r Repo
	if err := json.Unmarshal(b, &r); err != nil || r.FullName == "" || r.CloneURL == "" {
		return Repo{}, errors.New("GitHub's answer is no repository")
	}
	return r, nil
}
