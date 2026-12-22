package forge_test

// The contract suite of the pull request, release and pages ports (VC3.2): each case runs on the fake, and on the
// real door against the fake's HTTP side. Nothing here writes to GitHub (DEC-U40).

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/issues"
)

// ports are the three ports of VC3.2.
type ports interface {
	issues.Pulls
	issues.Releases
	issues.Pages
}

var (
	allPulls   = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/pulls$`)
	onePull    = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/pulls/(\d+)$`)
	tagRef     = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/git/ref/tags/(.+)$`)
	allRels    = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/releases$`)
	relByTag   = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/releases/tags/(.+)$`)
	relAssets  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/releases/(\d+)/assets$`)
	oneAsset   = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/releases/assets/(\d+)$`)
	pagesRoute = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/pages$`)
)

func say(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func notFound(w http.ResponseWriter) {
	say(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
}

func pullJSON(p issues.PullRef) map[string]any {
	m := map[string]any{"number": p.Number, "html_url": p.URL, "state": p.State, "merged": p.Merged}
	if p.Merged {
		m["merged_at"] = "2026-12-20T10:00:00Z"
		m["merge_commit_sha"] = p.MergeCommit
	}
	return m
}

func assetJSON(a issues.Asset) map[string]any {
	return map[string]any{"id": a.ID, "name": a.Name, "size": a.Size, "browser_download_url": a.URL}
}

func releaseJSON(r issues.ReleaseRef) map[string]any {
	as := []map[string]any{}
	for _, a := range r.Assets {
		as = append(as, assetJSON(a))
	}
	return map[string]any{"id": r.ID, "html_url": r.URL, "tag_name": r.Tag, "assets": as}
}

// forgeRoute serves the routes of VC3.2 over the fake. It gives (nil, true) when it has answered, (body, true) for
// a read that the caller answers with ETag and rate, and (nil, false) for a route it does not know.
func (h *hub) forgeRoute(w http.ResponseWriter, r *http.Request) (any, bool) {
	var in struct {
		Head, Base, Title, Body, Tag string
		Name                         string
		Draft, Prerelease            bool
		TagName                      string `json:"tag_name"`
		Source                       struct{ Branch, Path string }
	}
	if r.Body != nil && r.Header.Get("Content-Type") == "application/json" {
		_ = json.NewDecoder(r.Body).Decode(&in)
	}
	f := h.fake
	switch {
	case allPulls.MatchString(r.URL.Path) && r.Method == http.MethodGet:
		m := allPulls.FindStringSubmatch(r.URL.Path)
		head := r.URL.Query().Get("head")
		if _, b, ok := strings.Cut(head, ":"); ok {
			head = b
		}
		ps, _ := f.ListPulls(m[1], head)
		out := []map[string]any{}
		for _, p := range ps {
			out = append(out, pullJSON(p))
		}
		return out, true
	case allPulls.MatchString(r.URL.Path) && r.Method == http.MethodPost:
		m := allPulls.FindStringSubmatch(r.URL.Path)
		p, err := f.NewPull(m[1], issues.Pull{Head: in.Head, Base: in.Base, Title: in.Title, Body: in.Body, Draft: in.Draft})
		if err != nil {
			say(w, http.StatusUnprocessableEntity, map[string]string{"message": "A pull request already exists"})
			return nil, true
		}
		h.count()
		say(w, http.StatusCreated, pullJSON(p))
		return nil, true
	case onePull.MatchString(r.URL.Path):
		m := onePull.FindStringSubmatch(r.URL.Path)
		n, _ := strconv.Atoi(m[2])
		p, err := f.GetPull(m[1], n)
		if err != nil {
			notFound(w)
			return nil, true
		}
		return pullJSON(p), true
	case tagRef.MatchString(r.URL.Path):
		m := tagRef.FindStringSubmatch(r.URL.Path)
		if !f.HasTag(m[1], m[2]) {
			notFound(w)
			return nil, true
		}
		return map[string]any{"ref": "refs/tags/" + m[2]}, true
	case relByTag.MatchString(r.URL.Path):
		m := relByTag.FindStringSubmatch(r.URL.Path)
		rel, err := f.GetRelease(m[1], m[2])
		if err != nil {
			notFound(w)
			return nil, true
		}
		return releaseJSON(rel), true
	case allRels.MatchString(r.URL.Path) && r.Method == http.MethodPost:
		m := allRels.FindStringSubmatch(r.URL.Path)
		rel, err := f.NewRelease(m[1], issues.Release{Tag: in.TagName, Name: in.Name, Notes: in.Body, Draft: in.Draft, Prerelease: in.Prerelease})
		if err != nil {
			say(w, http.StatusUnprocessableEntity, map[string]string{"message": "Validation Failed: already_exists"})
			return nil, true
		}
		h.count()
		say(w, http.StatusCreated, releaseJSON(rel))
		return nil, true
	case relAssets.MatchString(r.URL.Path) && r.Method == http.MethodGet:
		m := relAssets.FindStringSubmatch(r.URL.Path)
		id, _ := strconv.ParseInt(m[2], 10, 64)
		rel, ok := f.ReleaseByID(m[1], id)
		if !ok {
			notFound(w)
			return nil, true
		}
		return releaseJSON(rel)["assets"], true
	case relAssets.MatchString(r.URL.Path) && r.Method == http.MethodPost:
		m := relAssets.FindStringSubmatch(r.URL.Path)
		id, _ := strconv.ParseInt(m[2], 10, 64)
		data, _ := io.ReadAll(r.Body)
		a, err := f.NewAsset(m[1], id, r.URL.Query().Get("name"), data)
		if errors.Is(err, issues.ErrNotFound) {
			notFound(w)
			return nil, true
		}
		if err != nil {
			say(w, http.StatusUnprocessableEntity, map[string]string{"message": "Validation Failed: already_exists"})
			return nil, true
		}
		h.count()
		say(w, http.StatusCreated, assetJSON(a))
		return nil, true
	case oneAsset.MatchString(r.URL.Path) && r.Method == http.MethodDelete:
		m := oneAsset.FindStringSubmatch(r.URL.Path)
		id, _ := strconv.ParseInt(m[2], 10, 64)
		if err := f.DeleteAsset(m[1], id); err != nil {
			notFound(w)
			return nil, true
		}
		h.count()
		w.WriteHeader(http.StatusNoContent)
		return nil, true
	case pagesRoute.MatchString(r.URL.Path):
		m := pagesRoute.FindStringSubmatch(r.URL.Path)
		site, err := f.PagesSite(m[1])
		switch r.Method {
		case http.MethodGet:
			if err != nil {
				notFound(w)
				return nil, true
			}
			return map[string]any{"html_url": site.URL, "source": map[string]string{"branch": site.Branch, "path": site.Path}}, true
		case http.MethodPost, http.MethodPut:
			if (r.Method == http.MethodPost) == (err == nil) {
				say(w, http.StatusConflict, map[string]string{"message": "wrong verb for this site"})
				return nil, true
			}
			_ = f.SetPagesSource(m[1], in.Source.Branch, in.Source.Path)
			h.count()
			if r.Method == http.MethodPut {
				w.WriteHeader(http.StatusNoContent)
				return nil, true
			}
			say(w, http.StatusCreated, nil)
			return nil, true
		}
	}
	return nil, false
}

// eachPorts runs a case on the fake and on the real door over the fake. The real door's upload address is the hub.
func eachPorts(t *testing.T, run func(t *testing.T, p ports, f *issues.Fake)) {
	t.Run("fake", func(t *testing.T) {
		f := world()
		run(t, f, f)
	})
	t.Run("real", func(t *testing.T) {
		f := world()
		h := newHub(t, f)
		d := h.door(t)
		d.UploadBase = h.srv.URL
		run(t, d, f)
	})
}

var _ ports = (*forge.Real)(nil)

// G-T1 (IF6.d): a pull request closes its issue only when it is merged.
func TestPullClosesItsIssueOnlyWhenMerged(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, f *issues.Fake) {
		ref, err := p.OpenPull(repo, issues.Pull{Head: "work/WP-12", Base: "main", Title: "WP-12", Body: "the package", Issue: 12})
		if err != nil {
			t.Fatal(err)
		}
		if ref.Number < 1 || ref.State != "open" || ref.Merged {
			t.Fatalf("got %+v", ref)
		}
		if got := f.Now(repo, 12).State; got != "open" {
			t.Fatalf("issue 12 is %s after the pull request opened", got)
		}
		if err := f.Merge(repo, ref.Number); err != nil {
			t.Fatal(err)
		}
		if got := f.Now(repo, 12).State; got != "closed" {
			t.Fatalf("issue 12 is %s after the merge", got)
		}
		if got := f.Now(repo, 11).State; got != "open" {
			t.Fatalf("issue 11 is %s: the merge closed an issue the body does not name", got)
		}
		got, err := p.GetPull(repo, ref.Number)
		if err != nil || !got.Merged || got.State != "closed" || got.MergeCommit == "" {
			t.Fatalf("after the merge: %+v, %v", got, err)
		}
	})
}

// G-T1b: the body ends with "Closes #n" once; a body that has it keeps it single.
func TestClosesLine(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{"", "Closes #12"},
		{"text", "text\n\nCloses #12"},
		{"text\n", "text\n\nCloses #12"},
		{"text\n\nCloses #12", "text\n\nCloses #12"},
	} {
		if got := issues.Closes(c.body, 12); got != c.want {
			t.Errorf("Closes(%q) = %q, want %q", c.body, got, c.want)
		}
	}
	if issues.Closes("text", 0) != "text" {
		t.Error("no issue: the body stays")
	}
}

// G-T2: a second OpenPull of one head gives the first, and the host holds one pull request.
func TestSecondOpenPullGivesTheFirst(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, f *issues.Fake) {
		in := issues.Pull{Head: "work/WP-12", Base: "main", Title: "WP-12", Issue: 12}
		a, err := p.OpenPull(repo, in)
		if err != nil {
			t.Fatal(err)
		}
		b, err := p.OpenPull(repo, in)
		if err != nil {
			t.Fatal(err)
		}
		if a.Number != b.Number {
			t.Fatalf("opened %d, then %d", a.Number, b.Number)
		}
		all, err := p.ListPulls(repo, "work/WP-12")
		if err != nil || len(all) != 1 {
			t.Fatalf("pull requests of the head: %v, %v", all, err)
		}
		other, err := p.OpenPull(repo, issues.Pull{Head: "work/WP-11", Base: "main", Title: "WP-11"})
		if err != nil || other.Number == a.Number {
			t.Fatalf("another head must get its own: %+v, %v", other, err)
		}
		if all, _ := p.ListPulls(repo, ""); len(all) != 2 {
			t.Fatalf("all pull requests: %v", all)
		}
	})
}

// A merged pull request of a head does not stop the next one of that head.
func TestMergedPullDoesNotBlockANewOne(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, f *issues.Fake) {
		in := issues.Pull{Head: "work/WP-12", Base: "main", Title: "WP-12"}
		a, _ := p.OpenPull(repo, in)
		if err := f.Merge(repo, a.Number); err != nil {
			t.Fatal(err)
		}
		b, err := p.OpenPull(repo, in)
		if err != nil || b.Number == a.Number {
			t.Fatalf("got %+v, %v", b, err)
		}
	})
}

func TestGetMissingPullIsNotFound(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, _ *issues.Fake) {
		if _, err := p.GetPull(repo, 99); !errors.Is(err, issues.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
}

// G-T3: a release on a pushed tag with one file.
func TestReleaseWithOneFile(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, f *issues.Fake) {
		f.AddTag(repo, "v1.0.0")
		rel, err := p.MakeRelease(repo, issues.Release{Tag: "v1.0.0", Name: "1.0.0", Notes: "first"})
		if err != nil {
			t.Fatal(err)
		}
		if rel.ID == 0 || rel.Tag != "v1.0.0" {
			t.Fatalf("got %+v", rel)
		}
		a, err := p.Attach(repo, rel.ID, "se.zip", []byte("12345"))
		if err != nil || a.Name != "se.zip" || a.Size != 5 {
			t.Fatalf("got %+v, %v", a, err)
		}
		got, err := p.GetRelease(repo, "v1.0.0")
		if err != nil || got.ID != rel.ID || len(got.Assets) != 1 || got.Assets[0].Name != "se.zip" || got.Assets[0].Size != 5 {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
}

// G-T4: a release on a tag that is not on the remote is refused, and nothing is made.
func TestReleaseOnAMissingTagIsRefused(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, f *issues.Fake) {
		_, err := p.MakeRelease(repo, issues.Release{Tag: "v9.9.9", Name: "9.9.9"})
		if !errors.Is(err, issues.ErrNoTag) {
			t.Fatalf("want ErrNoTag, got %v", err)
		}
		if _, err := p.GetRelease(repo, "v9.9.9"); !errors.Is(err, issues.ErrNotFound) {
			t.Fatalf("a refused release exists: %v", err)
		}
	})
}

// G-T5: a rerun of MakeRelease and Attach changes nothing more: one release, one file, the new content.
func TestReleaseRerunChangesNothingMore(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, f *issues.Fake) {
		f.AddTag(repo, "v1.0.0")
		run := func(data string) issues.ReleaseRef {
			rel, err := p.MakeRelease(repo, issues.Release{Tag: "v1.0.0", Name: "1.0.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := p.Attach(repo, rel.ID, "se.zip", []byte(data)); err != nil {
				t.Fatal(err)
			}
			return rel
		}
		a := run("12345")
		b := run("123456")
		if a.ID != b.ID {
			t.Fatalf("releases %d and %d", a.ID, b.ID)
		}
		got, _ := p.GetRelease(repo, "v1.0.0")
		if len(got.Assets) != 1 || got.Assets[0].Size != 6 {
			t.Fatalf("assets after the rerun: %+v", got.Assets)
		}
		if n := f.ReleaseCount(repo); n != 1 {
			t.Fatalf("%d releases", n)
		}
		before := len(f.Writes())
		run("123456")
		if len(f.Writes())-before > 2 { // the file is replaced: a delete and an upload, no release
			t.Fatalf("a third run wrote %v", f.Writes()[before:])
		}
	})
}

func TestAttachToAMissingReleaseIsNotFound(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, _ *issues.Fake) {
		if _, err := p.Attach(repo, 4242, "x", []byte("x")); !errors.Is(err, issues.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
}

// G-T6: pages point at gh-pages.
func TestPagesPointAtGhPages(t *testing.T) {
	eachPorts(t, func(t *testing.T, p ports, _ *issues.Fake) {
		if _, err := p.PagesSite(repo); !errors.Is(err, issues.ErrNotFound) {
			t.Fatalf("no site yet: want ErrNotFound, got %v", err)
		}
		if err := p.SetPagesSource(repo, "gh-pages", "/"); err != nil {
			t.Fatal(err)
		}
		s, err := p.PagesSite(repo)
		if err != nil || s.Branch != "gh-pages" || s.Path != "/" || s.URL == "" {
			t.Fatalf("got %+v, %v", s, err)
		}
		if err := p.SetPagesSource(repo, "docs-branch", "/docs"); err != nil {
			t.Fatal(err)
		}
		s, _ = p.PagesSite(repo)
		if s.Branch != "docs-branch" || s.Path != "/docs" {
			t.Fatalf("after the second set: %+v", s)
		}
	})
}

// G-T7: no token is refused with the remedy; a token GitHub refuses gives an error that names the call, for each call.
func TestNoTokenIsRefusedForEachCall(t *testing.T) {
	if _, err := forge.NewFrom(map[string]string{}, nil, time.Now); err == nil || !strings.Contains(err.Error(), forge.TokenEnv) {
		t.Fatalf("no token: want the remedy, got %v", err)
	}
	h := newHub(t, world())
	d := h.door(t)
	d.UploadBase = h.srv.URL
	d.Token = "wrong"
	var e *forge.Error
	for name, call := range map[string]func() error{
		"OpenPull":       func() error { _, err := d.OpenPull(repo, issues.Pull{Head: "a", Base: "main"}); return err },
		"GetPull":        func() error { _, err := d.GetPull(repo, 1); return err },
		"ListPulls":      func() error { _, err := d.ListPulls(repo, "a"); return err },
		"MakeRelease":    func() error { _, err := d.MakeRelease(repo, issues.Release{Tag: "v1"}); return err },
		"Attach":         func() error { _, err := d.Attach(repo, 1, "x", nil); return err },
		"GetRelease":     func() error { _, err := d.GetRelease(repo, "v1"); return err },
		"PagesSite":      func() error { _, err := d.PagesSite(repo); return err },
		"SetPagesSource": func() error { return d.SetPagesSource(repo, "gh-pages", "/") },
	} {
		err := call()
		if !errors.As(err, &e) || e.Status != http.StatusUnauthorized || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: want a 401 error that names the call, got %v", name, err)
		}
	}
}

// G-T8: an unchanged list of pull requests costs no rate, and sends If-None-Match.
func TestUnchangedPullListCostsNoRate(t *testing.T) {
	f := world()
	h := newHub(t, f)
	d := h.door(t)
	if _, err := d.OpenPull(repo, issues.Pull{Head: "work/WP-12", Base: "main", Title: "WP-12"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ListPulls(repo, "work/WP-12"); err != nil {
		t.Fatal(err)
	}
	before, n := h.Rate(), len(h.Calls())
	for range 10 {
		ps, err := d.ListPulls(repo, "work/WP-12")
		if err != nil || len(ps) != 1 {
			t.Fatalf("a 304 gave %v, %v", ps, err)
		}
	}
	if h.Rate() != before {
		t.Fatalf("rate %d -> %d", before, h.Rate())
	}
	for _, c := range h.Calls()[n:] {
		if len(strings.Fields(c)) != 3 {
			t.Fatalf("a list without If-None-Match: %q", c)
		}
	}
}

// The list asks for the head as owner:branch, as GitHub wants it.
func TestListPullsNamesTheHeadWithItsOwner(t *testing.T) {
	h := newHub(t, world())
	d := h.door(t)
	var got string
	rt := d.Client.Transport
	d.Client = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/repos/"+repo+"/pulls" {
			got, _ = url.QueryUnescape(r.URL.Query().Get("head"))
		}
		if rt == nil {
			rt = http.DefaultTransport
		}
		return rt.RoundTrip(r)
	})}
	if _, err := d.ListPulls(repo, "work/WP-12"); err != nil {
		t.Fatal(err)
	}
	if got != "acme:work/WP-12" {
		t.Fatalf("head %q", got)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
