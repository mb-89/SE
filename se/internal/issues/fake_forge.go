package issues

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

// The fake's side of VC3.2: pull requests, releases with files, and pages. The ports (OpenPull, MakeRelease, Attach,
// SetPagesSource ...) act as the real door does. The raw calls (NewPull, NewRelease, NewAsset) act as GitHub does: they
// refuse what GitHub refuses, so a door that skips its own check is found.

type fakePull struct {
	Pull
	ref PullRef
}

type fakeRelease struct {
	ref ReleaseRef
}

// forgeState is the fake's pull requests, tags, releases and pages, by repository.
type forgeState struct {
	pulls   map[string][]*fakePull
	tags    map[string][]string
	rels    map[string][]*fakeRelease
	pages   map[string]Site
	nextRel int64
	nextAst int64
}

func (f *Fake) forge() *forgeState {
	if f.fs == nil {
		f.fs = &forgeState{pulls: map[string][]*fakePull{}, tags: map[string][]string{}, rels: map[string][]*fakeRelease{},
			pages: map[string]Site{}, nextRel: 5000, nextAst: 9000}
	}
	return f.fs
}

// ErrPullExists is GitHub's refusal of a second open pull request for one head.
var ErrPullExists = errors.New("a pull request of this head is open already")

// ErrAssetExists is GitHub's refusal of a second file of one name on a release.
var ErrAssetExists = errors.New("the release has a file of this name")

var closesLine = regexp.MustCompile(`(?m)^Closes #(\d+)\s*$`)

// AddTag puts a tag on the remote, as a gate's push does.
func (f *Fake) AddTag(repo, tag string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fs := f.forge()
	if !slices.Contains(fs.tags[repo], tag) {
		fs.tags[repo] = append(fs.tags[repo], tag)
	}
}

// HasTag says whether the remote has the tag.
func (f *Fake) HasTag(repo, tag string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.forge().tags[repo], tag)
}

// Merge merges the pull request, as a person does: no log line. It closes each issue that the body names with a
// line "Closes #n" (IF6.d). A pull request that is closed already is ErrNotFound.
func (f *Fake) Merge(repo string, number int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	ps := f.forge().pulls[repo]
	if number < 1 || number > len(ps) || ps[number-1].ref.State != "open" {
		return fmt.Errorf("%s pull request %d: %w", repo, number, ErrNotFound)
	}
	p := ps[number-1]
	p.ref.State, p.ref.Merged = "closed", true
	p.ref.MergeCommit = fmt.Sprintf("%040x", 0xabc000+number)
	for _, m := range closesLine.FindAllStringSubmatch(p.Body, -1) {
		n, _ := strconv.Atoi(m[1])
		if n >= 1 && n <= len(f.issues[repo]) {
			fi := f.issues[repo][n-1]
			fi.State, fi.StateReason = "closed", "completed"
		}
	}
	return nil
}

// NewPull opens a pull request as GitHub does: no check of the body, and ErrPullExists when the head has an open one.
func (f *Fake) NewPull(repo string, p Pull) (PullRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.newPull(repo, p)
}

func (f *Fake) newPull(repo string, p Pull) (PullRef, error) {
	fs := f.forge()
	for _, o := range fs.pulls[repo] {
		if o.Head == p.Head && o.ref.State == "open" {
			return PullRef{}, ErrPullExists
		}
	}
	n := len(fs.pulls[repo]) + 1
	if err := f.write("pull", repo, n, p.Head); err != nil {
		return PullRef{}, err
	}
	ref := PullRef{Number: n, URL: fmt.Sprintf("https://github.com/%s/pull/%d", repo, n), State: "open"}
	fs.pulls[repo] = append(fs.pulls[repo], &fakePull{Pull: p, ref: ref})
	return ref, nil
}

func (f *Fake) OpenPull(repo string, p Pull) (PullRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.forge().pulls[repo] {
		if o.Head == p.Head && o.ref.State == "open" {
			return o.ref, nil
		}
	}
	p.Body = Closes(p.Body, p.Issue)
	return f.newPull(repo, p)
}

func (f *Fake) GetPull(repo string, number int) (PullRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	ps := f.forge().pulls[repo]
	if number < 1 || number > len(ps) {
		return PullRef{}, fmt.Errorf("%s pull request %d: %w", repo, number, ErrNotFound)
	}
	return ps[number-1].ref, nil
}

func (f *Fake) ListPulls(repo, head string) ([]PullRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	var out []PullRef
	for _, p := range f.forge().pulls[repo] {
		if head == "" || p.Head == head {
			out = append(out, p.ref)
		}
	}
	return out, nil
}

func (f *Fake) release(repo string, id int64) *fakeRelease {
	for _, r := range f.forge().rels[repo] {
		if r.ref.ID == id {
			return r
		}
	}
	return nil
}

// NewRelease makes a release as GitHub does: it makes the tag when the remote has none, and refuses a second release
// of one tag.
func (f *Fake) NewRelease(repo string, r Release) (ReleaseRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.newRelease(repo, r)
}

func (f *Fake) newRelease(repo string, r Release) (ReleaseRef, error) {
	fs := f.forge()
	for _, o := range fs.rels[repo] {
		if o.ref.Tag == r.Tag {
			return ReleaseRef{}, fmt.Errorf("release of %s: already exists", r.Tag)
		}
	}
	if err := f.write("release", repo, 0, r.Tag); err != nil {
		return ReleaseRef{}, err
	}
	if !slices.Contains(fs.tags[repo], r.Tag) {
		fs.tags[repo] = append(fs.tags[repo], r.Tag)
	}
	fs.nextRel++
	ref := ReleaseRef{ID: fs.nextRel, Tag: r.Tag, URL: fmt.Sprintf("https://github.com/%s/releases/tag/%s", repo, r.Tag)}
	fs.rels[repo] = append(fs.rels[repo], &fakeRelease{ref: ref})
	return ref, nil
}

// ReleaseByID gives the release with the id.
func (f *Fake) ReleaseByID(repo string, id int64) (ReleaseRef, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r := f.release(repo, id); r != nil {
		return r.ref, true
	}
	return ReleaseRef{}, false
}

// ReleaseCount gives the number of releases of the repository.
func (f *Fake) ReleaseCount(repo string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.forge().rels[repo])
}

func (f *Fake) MakeRelease(repo string, r Release) (ReleaseRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.forge().rels[repo] {
		if o.ref.Tag == r.Tag {
			return o.ref, nil
		}
	}
	if !slices.Contains(f.forge().tags[repo], r.Tag) {
		return ReleaseRef{}, fmt.Errorf("release of %s in %s: %w", r.Tag, repo, ErrNoTag)
	}
	return f.newRelease(repo, r)
}

func (f *Fake) GetRelease(repo, tag string) (ReleaseRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	for _, o := range f.forge().rels[repo] {
		if o.ref.Tag == tag {
			return o.ref, nil
		}
	}
	return ReleaseRef{}, fmt.Errorf("release of %s in %s: %w", tag, repo, ErrNotFound)
}

// NewAsset puts a file on a release as GitHub does: a second file of one name is refused.
func (f *Fake) NewAsset(repo string, id int64, name string, data []byte) (Asset, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.newAsset(repo, id, name, data)
}

func (f *Fake) newAsset(repo string, id int64, name string, data []byte) (Asset, error) {
	r := f.release(repo, id)
	if r == nil {
		return Asset{}, fmt.Errorf("%s release %d: %w", repo, id, ErrNotFound)
	}
	for _, a := range r.ref.Assets {
		if a.Name == name {
			return Asset{}, ErrAssetExists
		}
	}
	if err := f.write("asset", repo, 0, r.ref.Tag+"/"+name); err != nil {
		return Asset{}, err
	}
	fs := f.forge()
	fs.nextAst++
	a := Asset{ID: fs.nextAst, Name: name, Size: len(data), URL: fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, r.ref.Tag, name)}
	r.ref.Assets = append(r.ref.Assets, a)
	return a, nil
}

// DeleteAsset removes a file from its release.
func (f *Fake) DeleteAsset(repo string, assetID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.deleteAsset(repo, assetID)
}

func (f *Fake) deleteAsset(repo string, assetID int64) error {
	for _, r := range f.forge().rels[repo] {
		for i, a := range r.ref.Assets {
			if a.ID == assetID {
				if err := f.write("unasset", repo, 0, r.ref.Tag+"/"+a.Name); err != nil {
					return err
				}
				r.ref.Assets = slices.Delete(slices.Clone(r.ref.Assets), i, i+1)
				return nil
			}
		}
	}
	return fmt.Errorf("%s file %d: %w", repo, assetID, ErrNotFound)
}

func (f *Fake) Attach(repo string, id int64, name string, data []byte) (Asset, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := f.release(repo, id)
	if r == nil {
		return Asset{}, fmt.Errorf("%s release %d: %w", repo, id, ErrNotFound)
	}
	for _, a := range r.ref.Assets {
		if a.Name == name {
			if err := f.deleteAsset(repo, a.ID); err != nil {
				return Asset{}, err
			}
			break
		}
	}
	return f.newAsset(repo, id, name, data)
}

func (f *Fake) PagesSite(repo string) (Site, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	s, ok := f.forge().pages[repo]
	if !ok {
		return Site{}, fmt.Errorf("pages of %s: %w", repo, ErrNotFound)
	}
	return s, nil
}

func (f *Fake) SetPagesSource(repo, branch, path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.write("pages", repo, 0, branch+path); err != nil {
		return err
	}
	owner, name, _ := cutRepo(repo)
	f.forge().pages[repo] = Site{URL: fmt.Sprintf("https://%s.github.io/%s/", owner, name), Branch: branch, Path: path}
	return nil
}

func cutRepo(repo string) (string, string, bool) {
	for i := 0; i < len(repo); i++ {
		if repo[i] == '/' {
			return repo[:i], repo[i+1:], true
		}
	}
	return repo, "", false
}

var (
	_ Pulls    = (*Fake)(nil)
	_ Releases = (*Fake)(nil)
	_ Pages    = (*Fake)(nil)
)
