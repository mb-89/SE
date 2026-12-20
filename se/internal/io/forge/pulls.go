package forge

// The pull request, release and pages calls of the forge door (VC3.2). They follow the rules of the issue calls: the
// token, the API version, the ETag on lists and reads, and an error that names the call.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"se/internal/issues"
)

// The ports of VC3.2, named here for the elements that reach them through the door.
type (
	Pulls    = issues.Pulls
	Releases = issues.Releases
	Pages    = issues.Pages
)

var (
	_ Pulls    = (*Real)(nil)
	_ Releases = (*Real)(nil)
	_ Pages    = (*Real)(nil)
)

// call names the call of an error: "OpenPull acme/app: GitHub answered 401: Bad credentials".
func call(name, repo string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s %s: %w", name, repo, err)
}

// notFound turns a 404 into ErrNotFound, which names what was not found.
func notFound(what string, err error) error {
	var e *Error
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		return fmt.Errorf("%s: %w", what, issues.ErrNotFound)
	}
	return err
}

type ghPull struct {
	Number      int     `json:"number"`
	URL         string  `json:"html_url"`
	State       string  `json:"state"`
	Merged      bool    `json:"merged"`
	MergedAt    *string `json:"merged_at"`
	MergeCommit *string `json:"merge_commit_sha"`
}

func (g ghPull) ref() issues.PullRef {
	r := issues.PullRef{Number: g.Number, URL: g.URL, State: g.State, Merged: g.Merged || g.MergedAt != nil}
	if r.Merged && g.MergeCommit != nil {
		r.MergeCommit = *g.MergeCommit
	}
	return r
}

// owner gives the owner of owner/name.
func owner(repo string) string { o, _, _ := strings.Cut(repo, "/"); return o }

// listPulls is ListPulls with the error not yet named, so OpenPull names its own call.
func (d *Real) listPulls(repo, head string) ([]issues.PullRef, error) {
	q := url.Values{"state": {"all"}, "sort": {"created"}, "direction": {"asc"}, "per_page": {"100"}}
	if head != "" {
		if !strings.Contains(head, ":") {
			head = owner(repo) + ":" + head
		}
		q.Set("head", head)
	}
	pages, err := d.list(d.repoURL(repo, "/pulls?"+q.Encode()))
	if err != nil {
		return nil, err
	}
	var out []issues.PullRef
	for _, b := range pages {
		var gs []ghPull
		if err := json.Unmarshal(b, &gs); err != nil {
			return nil, fmt.Errorf("GitHub's list is no list of pull requests: %w", err)
		}
		for _, g := range gs {
			out = append(out, g.ref())
		}
	}
	return out, nil
}

// ListPulls reads the pull requests of the head branch of the repository itself; GitHub wants the head as
// owner:branch. An empty head gives all. The list is sent with If-None-Match, so an unchanged list costs no rate.
func (d *Real) ListPulls(repo, head string) ([]issues.PullRef, error) {
	out, err := d.listPulls(repo, head)
	return out, call("ListPulls", repo, err)
}

func (d *Real) GetPull(repo string, number int) (issues.PullRef, error) {
	pages, err := d.list(d.repoURL(repo, fmt.Sprintf("/pulls/%d", number)))
	if err != nil {
		return issues.PullRef{}, call("GetPull", repo, notFound(fmt.Sprintf("pull request %d", number), err))
	}
	var g ghPull
	if err := json.Unmarshal(pages[0], &g); err != nil {
		return issues.PullRef{}, call("GetPull", repo, fmt.Errorf("GitHub's answer is no pull request: %w", err))
	}
	return g.ref(), nil
}

// OpenPull lists the pull requests of the head first and gives the open one it finds: a retry after a lost answer
// opens no second (G2). The body ends with "Closes #<issue>" when p names an issue (G3).
func (d *Real) OpenPull(repo string, p issues.Pull) (issues.PullRef, error) {
	found, err := d.listPulls(repo, p.Head)
	if err != nil {
		return issues.PullRef{}, call("OpenPull", repo, err)
	}
	for _, r := range found {
		if r.State == "open" {
			return r, nil
		}
	}
	in := map[string]any{"head": p.Head, "base": p.Base, "title": p.Title, "body": issues.Closes(p.Body, p.Issue), "draft": p.Draft}
	b, _, _, err := d.do(http.MethodPost, d.repoURL(repo, "/pulls"), in, "")
	if err != nil {
		return issues.PullRef{}, call("OpenPull", repo, err)
	}
	var g ghPull
	if err := json.Unmarshal(b, &g); err != nil {
		return issues.PullRef{}, call("OpenPull", repo, fmt.Errorf("GitHub's answer is no pull request: %w", err))
	}
	return g.ref(), nil
}

type ghAsset struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int    `json:"size"`
	URL  string `json:"browser_download_url"`
}

func (g ghAsset) asset() issues.Asset {
	return issues.Asset{ID: g.ID, Name: g.Name, Size: g.Size, URL: g.URL}
}

type ghRelease struct {
	ID     int64     `json:"id"`
	URL    string    `json:"html_url"`
	Tag    string    `json:"tag_name"`
	Assets []ghAsset `json:"assets"`
}

func (g ghRelease) ref() issues.ReleaseRef {
	r := issues.ReleaseRef{ID: g.ID, URL: g.URL, Tag: g.Tag}
	for _, a := range g.Assets {
		r.Assets = append(r.Assets, a.asset())
	}
	return r
}

func releaseOf(b []byte) (issues.ReleaseRef, error) {
	var g ghRelease
	if err := json.Unmarshal(b, &g); err != nil {
		return issues.ReleaseRef{}, fmt.Errorf("GitHub's answer is no release: %w", err)
	}
	return g.ref(), nil
}

// getRelease is GetRelease with the error not yet named.
func (d *Real) getRelease(repo, tag string) (issues.ReleaseRef, error) {
	pages, err := d.list(d.repoURL(repo, "/releases/tags/"+url.PathEscape(tag)))
	if err != nil {
		return issues.ReleaseRef{}, notFound("release of "+tag, err)
	}
	return releaseOf(pages[0])
}

func (d *Real) GetRelease(repo, tag string) (issues.ReleaseRef, error) {
	r, err := d.getRelease(repo, tag)
	return r, call("GetRelease", repo, err)
}

// MakeRelease gives the release of the tag when there is one. Else it asks the remote for the tag and refuses a tag
// it does not have: GitHub would make that tag itself, and the tag is Git's (G4, G5).
func (d *Real) MakeRelease(repo string, r issues.Release) (issues.ReleaseRef, error) {
	if have, err := d.getRelease(repo, r.Tag); err == nil {
		return have, nil
	} else if !errors.Is(err, issues.ErrNotFound) {
		return issues.ReleaseRef{}, call("MakeRelease", repo, err)
	}
	if _, err := d.list(d.repoURL(repo, "/git/ref/tags/"+url.PathEscape(r.Tag))); err != nil {
		if errors.Is(notFound("", err), issues.ErrNotFound) {
			return issues.ReleaseRef{}, fmt.Errorf("MakeRelease %s: tag %s: %w", repo, r.Tag, issues.ErrNoTag)
		}
		return issues.ReleaseRef{}, call("MakeRelease", repo, err)
	}
	in := map[string]any{"tag_name": r.Tag, "name": r.Name, "body": r.Notes, "draft": r.Draft, "prerelease": r.Prerelease}
	b, _, _, err := d.do(http.MethodPost, d.repoURL(repo, "/releases"), in, "")
	if err != nil {
		return issues.ReleaseRef{}, call("MakeRelease", repo, err)
	}
	ref, err := releaseOf(b)
	return ref, call("MakeRelease", repo, err)
}

// Attach replaces a file of that name: it deletes the old one, then uploads (G5).
func (d *Real) Attach(repo string, id int64, name string, data []byte) (issues.Asset, error) {
	pages, err := d.list(d.repoURL(repo, fmt.Sprintf("/releases/%d/assets?per_page=100", id)))
	if err != nil {
		return issues.Asset{}, call("Attach", repo, notFound(fmt.Sprintf("release %d", id), err))
	}
	for _, b := range pages {
		var as []ghAsset
		if err := json.Unmarshal(b, &as); err != nil {
			return issues.Asset{}, call("Attach", repo, fmt.Errorf("GitHub's list is no list of files: %w", err))
		}
		for _, a := range as {
			if a.Name != name {
				continue
			}
			if _, _, _, err := d.do(http.MethodDelete, d.repoURL(repo, fmt.Sprintf("/releases/assets/%d", a.ID)), nil, ""); err != nil {
				return issues.Asset{}, call("Attach", repo, err)
			}
		}
	}
	u := fmt.Sprintf("%s/repos/%s/releases/%d/assets?name=%s", d.UploadBase, repo, id, url.QueryEscape(name))
	b, _, _, err := d.send(http.MethodPost, u, bytes.NewReader(data), "application/octet-stream", "")
	if err != nil {
		return issues.Asset{}, call("Attach", repo, err)
	}
	var g ghAsset
	if err := json.Unmarshal(b, &g); err != nil {
		return issues.Asset{}, call("Attach", repo, fmt.Errorf("GitHub's answer is no file: %w", err))
	}
	return g.asset(), nil
}

// pagesSite is PagesSite with the error not yet named.
func (d *Real) pagesSite(repo string) (issues.Site, error) {
	pages, err := d.list(d.repoURL(repo, "/pages"))
	if err != nil {
		return issues.Site{}, notFound("pages of "+repo, err)
	}
	var g struct {
		URL    string `json:"html_url"`
		Source struct{ Branch, Path string }
	}
	if err := json.Unmarshal(pages[0], &g); err != nil {
		return issues.Site{}, fmt.Errorf("GitHub's answer is no pages site: %w", err)
	}
	return issues.Site{URL: g.URL, Branch: g.Source.Branch, Path: g.Source.Path}, nil
}

func (d *Real) PagesSite(repo string) (issues.Site, error) {
	s, err := d.pagesSite(repo)
	return s, call("PagesSite", repo, err)
}

// SetPagesSource points the site at the branch: a PUT when the site exists, else a POST that makes it.
func (d *Real) SetPagesSource(repo, branch, path string) error {
	in := map[string]any{"source": map[string]string{"branch": branch, "path": path}}
	method := http.MethodPut
	if _, err := d.pagesSite(repo); errors.Is(err, issues.ErrNotFound) {
		method = http.MethodPost
	} else if err != nil {
		return call("SetPagesSource", repo, err)
	}
	_, _, _, err := d.do(method, d.repoURL(repo, "/pages"), in, "")
	return call("SetPagesSource", repo, err)
}
