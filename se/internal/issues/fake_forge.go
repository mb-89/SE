package issues

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The fake's side of VC3.2: pull requests, releases with files, and pages. The ports (OpenPull, MakeRelease, Attach,
// SetPagesSource ...) act as the real door does. The raw calls (NewPull, NewRelease, NewAsset) act as GitHub does: they
// refuse what GitHub refuses, so a door that skips its own check is found.

type fakePull struct {
	Pull
	ref PullRef
}

// ErrPullExists is GitHub's refusal of a second open pull request for one head.
var ErrPullExists = errors.New("a pull request of this head is open already")

// ErrAssetExists is GitHub's refusal of a second file of one name on a release.
var ErrAssetExists = errors.New("the release has a file of this name")

var closesLine = regexp.MustCompile(`(?m)^Closes #(\d+)\s*$`)

// AddTag puts a tag on the remote, as a gate's push does.
func (f *Fake) AddTag(repo, tag string) {
	defer f.lock()()
	f.addTag(repo, tag)
}

func (f *Fake) addTag(repo, tag string) {
	if !slices.Contains(f.tags[repo], tag) {
		f.tags[repo] = append(f.tags[repo], tag)
	}
}

// HasTag says whether the remote has the tag.
func (f *Fake) HasTag(repo, tag string) bool {
	defer f.lock()()
	return slices.Contains(f.tags[repo], tag)
}

// pull gives the pull request with the number.
func (f *Fake) pull(repo string, number int) (*fakePull, error) {
	if ps := f.pulls[repo]; number >= 1 && number <= len(ps) {
		return ps[number-1], nil
	}
	return nil, fmt.Errorf("%s pull request %d: %w", repo, number, ErrNotFound)
}

// open gives the open pull request of the head, nil for none.
func (f *Fake) open(repo, head string) *fakePull {
	i := slices.IndexFunc(f.pulls[repo], func(p *fakePull) bool { return p.Head == head && p.ref.State == "open" })
	if i < 0 {
		return nil
	}
	return f.pulls[repo][i]
}

// Merge merges the pull request, as a person does: no log line. It closes each issue that the body names with a
// line "Closes #n" (IF6.d). A pull request that is closed already is ErrNotFound.
func (f *Fake) Merge(repo string, number int) error {
	defer f.lock()()
	p, err := f.pull(repo, number)
	if err != nil || p.ref.State != "open" {
		return fmt.Errorf("%s pull request %d: %w", repo, number, ErrNotFound)
	}
	p.ref.State, p.ref.Merged = "closed", true
	p.ref.MergeCommit = fmt.Sprintf("%040x", 0xabc000+number)
	for _, m := range closesLine.FindAllStringSubmatch(p.Body, -1) {
		n, _ := strconv.Atoi(m[1])
		if n >= 1 && n <= len(f.issues[repo]) {
			f.issues[repo][n-1] = "closed"
		}
	}
	return nil
}

// NewPull opens a pull request as GitHub does: no check of the body, and ErrPullExists when the head has an open one.
func (f *Fake) NewPull(repo string, p Pull) (PullRef, error) {
	defer f.lock()()
	return f.newPull(repo, p)
}

func (f *Fake) newPull(repo string, p Pull) (PullRef, error) {
	if f.open(repo, p.Head) != nil {
		return PullRef{}, ErrPullExists
	}
	n := len(f.pulls[repo]) + 1
	f.write("pull", repo, n, p.Head)
	ref := PullRef{Number: n, URL: fmt.Sprintf("https://github.com/%s/pull/%d", repo, n), State: "open"}
	f.pulls[repo] = append(f.pulls[repo], &fakePull{Pull: p, ref: ref})
	return ref, nil
}

func (f *Fake) OpenPull(repo string, p Pull) (PullRef, error) {
	defer f.lock()()
	if o := f.open(repo, p.Head); o != nil {
		return o.ref, nil
	}
	p.Body = Closes(p.Body, p.Issue)
	return f.newPull(repo, p)
}

func (f *Fake) GetPull(repo string, number int) (PullRef, error) {
	defer f.lock()()
	p, err := f.pull(repo, number)
	if err != nil {
		return PullRef{}, err
	}
	return p.ref, nil
}

func (f *Fake) ListPulls(repo, head string) ([]PullRef, error) {
	defer f.lock()()
	var out []PullRef
	for _, p := range f.pulls[repo] {
		if head == "" || p.Head == head {
			out = append(out, p.ref)
		}
	}
	return out, nil
}

// release gives the release that is the one asked for, nil for none.
func (f *Fake) release(repo string, is func(*ReleaseRef) bool) *ReleaseRef {
	if i := slices.IndexFunc(f.rels[repo], is); i >= 0 {
		return f.rels[repo][i]
	}
	return nil
}

func ofID(id int64) func(*ReleaseRef) bool { return func(r *ReleaseRef) bool { return r.ID == id } }
func ofTag(tag string) func(*ReleaseRef) bool {
	return func(r *ReleaseRef) bool { return r.Tag == tag }
}

// NewRelease makes a release as GitHub does: it makes the tag when the remote has none, and refuses a second release
// of one tag.
func (f *Fake) NewRelease(repo string, r Release) (ReleaseRef, error) {
	defer f.lock()()
	return f.newRelease(repo, r)
}

func (f *Fake) newRelease(repo string, r Release) (ReleaseRef, error) {
	if f.release(repo, ofTag(r.Tag)) != nil {
		return ReleaseRef{}, fmt.Errorf("release of %s: already exists", r.Tag)
	}
	f.write("release", repo, 0, r.Tag)
	f.addTag(repo, r.Tag)
	f.lastID++
	ref := ReleaseRef{ID: f.lastID, Tag: r.Tag, URL: fmt.Sprintf("https://github.com/%s/releases/tag/%s", repo, r.Tag)}
	f.rels[repo] = append(f.rels[repo], &ref)
	return ref, nil
}

// ReleaseByID gives the release with the id.
func (f *Fake) ReleaseByID(repo string, id int64) (ReleaseRef, bool) {
	defer f.lock()()
	if r := f.release(repo, ofID(id)); r != nil {
		return *r, true
	}
	return ReleaseRef{}, false
}

// ReleaseCount gives the number of releases of the repository.
func (f *Fake) ReleaseCount(repo string) int {
	defer f.lock()()
	return len(f.rels[repo])
}

func (f *Fake) MakeRelease(repo string, r Release) (ReleaseRef, error) {
	defer f.lock()()
	if o := f.release(repo, ofTag(r.Tag)); o != nil {
		return *o, nil
	}
	if !slices.Contains(f.tags[repo], r.Tag) {
		return ReleaseRef{}, fmt.Errorf("release of %s in %s: %w", r.Tag, repo, ErrNoTag)
	}
	return f.newRelease(repo, r)
}

func (f *Fake) GetRelease(repo, tag string) (ReleaseRef, error) {
	defer f.lock()()
	if o := f.release(repo, ofTag(tag)); o != nil {
		return *o, nil
	}
	return ReleaseRef{}, fmt.Errorf("release of %s in %s: %w", tag, repo, ErrNotFound)
}

// NewAsset puts a file on a release as GitHub does: a second file of one name is refused.
func (f *Fake) NewAsset(repo string, id int64, name string, data []byte) (Asset, error) {
	defer f.lock()()
	return f.newAsset(repo, id, name, data)
}

func (f *Fake) newAsset(repo string, id int64, name string, data []byte) (Asset, error) {
	r := f.release(repo, ofID(id))
	if r == nil {
		return Asset{}, fmt.Errorf("%s release %d: %w", repo, id, ErrNotFound)
	}
	if slices.ContainsFunc(r.Assets, func(a Asset) bool { return a.Name == name }) {
		return Asset{}, ErrAssetExists
	}
	f.write("asset", repo, 0, r.Tag+"/"+name)
	f.lastID++
	a := Asset{ID: f.lastID, Name: name, Size: len(data), URL: fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, r.Tag, name)}
	r.Assets = append(r.Assets, a)
	return a, nil
}

// DeleteAsset removes a file from its release.
func (f *Fake) DeleteAsset(repo string, assetID int64) error {
	defer f.lock()()
	return f.deleteAsset(repo, assetID)
}

func (f *Fake) deleteAsset(repo string, assetID int64) error {
	for _, r := range f.rels[repo] {
		if i := slices.IndexFunc(r.Assets, func(a Asset) bool { return a.ID == assetID }); i >= 0 {
			f.write("unasset", repo, 0, r.Tag+"/"+r.Assets[i].Name)
			r.Assets = slices.Delete(slices.Clone(r.Assets), i, i+1)
			return nil
		}
	}
	return fmt.Errorf("%s file %d: %w", repo, assetID, ErrNotFound)
}

func (f *Fake) Attach(repo string, id int64, name string, data []byte) (Asset, error) {
	defer f.lock()()
	if r := f.release(repo, ofID(id)); r != nil {
		if i := slices.IndexFunc(r.Assets, func(a Asset) bool { return a.Name == name }); i >= 0 {
			if err := f.deleteAsset(repo, r.Assets[i].ID); err != nil {
				return Asset{}, err
			}
		}
	}
	return f.newAsset(repo, id, name, data)
}

func (f *Fake) PagesSite(repo string) (Site, error) {
	defer f.lock()()
	s, ok := f.pages[repo]
	if !ok {
		return Site{}, fmt.Errorf("pages of %s: %w", repo, ErrNotFound)
	}
	return s, nil
}

func (f *Fake) SetPagesSource(repo, branch, path string) error {
	defer f.lock()()
	f.write("pages", repo, 0, branch+path)
	owner, name, _ := strings.Cut(repo, "/")
	f.pages[repo] = Site{URL: fmt.Sprintf("https://%s.github.io/%s/", owner, name), Branch: branch, Path: path}
	return nil
}

var (
	_ Pulls    = (*Fake)(nil)
	_ Releases = (*Fake)(nil)
	_ Pages    = (*Fake)(nil)
)
