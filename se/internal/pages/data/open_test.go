package data

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// O-1: the first open starts the server; a second open reuses it.
func TestStartsServerOnceAndReusesIt(t *testing.T) {
	w := newWorld(t)
	a, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	b, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	if len(w.servers.starts) != 1 || a.Link != b.Link || a.Link == "" {
		t.Errorf("starts %v, links %q and %q; want one start and one link", w.servers.starts, a.Link, b.Link)
	}
}

// O-2: a dead server is started again.
func TestDeadServerStartedAgain(t *testing.T) {
	w := newWorld(t)
	_, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	s, _ := w.sidecar.Get("page:ws:status")
	w.servers.dead[s] = true
	b, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	if len(w.servers.starts) != 2 || strings.Contains(b.Link, s.Token) {
		t.Errorf("starts %v, link %q; want a second start and the new server's link", w.servers.starts, b.Link)
	}
}

// O-3: the link of a vault page carries the live and the answers token on 127.0.0.1 (D5).
func TestLinkCarriesTokens(t *testing.T) {
	w := newWorld(t)
	a, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	if want := "http://127.0.0.1:40001/status.html?obs-live=t1&obs-answers=t1"; a.Link != want {
		t.Errorf("link %q; want %q", a.Link, want)
	}
}

// O-4: the vault of a served page is the declared output in <state>/pages/<workspace>/<page>/, and the server
// serves its manifest.
func TestVaultKeptInStateFolder(t *testing.T) {
	w := newWorld(t)
	_, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	files := w.vaults["/state/pages/ws/status"]
	if files["manifest.md"] == "" || files["wp-12.md"] == "" {
		t.Errorf("vaults %v; want the vault of status", w.vaults)
	}
	if want := []string{"vault /state/pages/ws/status/manifest.md"}; !slices.Equal(w.servers.starts, want) {
		t.Errorf("starts %v; want %v", w.servers.starts, want)
	}
}

// O-5: an open opens the browser once, on the link, and answers "opened <page>".
func TestOpensBrowserOnce(t *testing.T) {
	w := newWorld(t)
	a, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	if len(*w.browser) != 1 || (*w.browser)[0] != a.Link || a.Text != "opened status" {
		t.Errorf("browser %v, answer %+v; want one open of the link and \"opened status\"", *w.browser, a)
	}
}

// O-5: in a cloud session the answer is one line; no server starts and no browser opens.
func TestCloudSessionSaysItCannotOpen(t *testing.T) {
	w := newWorld(t)
	w.cloud = true
	a, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "cockpit")
	must(t, err)
	if a.Text != CloudLine || a.Link != "" || len(w.servers.starts) != 0 || len(*w.browser) != 0 {
		t.Errorf("answer %+v, starts %v, browser %v; want the cloud line only", a, w.servers.starts, *w.browser)
	}
}

// O-8: the cockpit starts the file server on the fixed port with CP1's file; no vault is built; an open after a
// restart of Pages gives the same address.
func TestCockpitIsServed(t *testing.T) {
	w := newWorld(t)
	a, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "cockpit")
	must(t, err)
	if want := []string{"file 47130 tools/cockpit/cockpit.html"}; !slices.Equal(w.servers.starts, want) {
		t.Errorf("starts %v; want %v", w.servers.starts, want)
	}
	if len(w.vaults) != 0 {
		t.Errorf("vaults %v; want none for the cockpit", w.vaults)
	}
	if want := "http://127.0.0.1:47130/cockpit.html?se-page=k1"; a.Link != want {
		t.Errorf("link %q; want %q", a.Link, want)
	}
	restarted := &List{}
	must(t, restarted.Register(Cockpit("tools/cockpit/cockpit.html")))
	b, err := Open(restarted, w.open(), Ask{Workspace: "other"}, "cockpit")
	must(t, err)
	if b.Link != a.Link || len(w.servers.starts) != 1 {
		t.Errorf("after a restart: %q, starts %v; want %q and no new start", b.Link, w.servers.starts, a.Link)
	}
}

// O-9: the workspace claims the server of each page it opens: page:<workspace>:<page>, and page:cockpit.
func TestServerFollowsWorkspaceClaim(t *testing.T) {
	w := newWorld(t)
	for _, p := range []string{"status", "cockpit"} {
		_, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, p)
		must(t, err)
	}
	if want := []string{"page:ws:status", "page:cockpit"}; !slices.Equal(*w.claims, want) {
		t.Errorf("claims %v; want %v", *w.claims, want)
	}
}

// O-10: Pages restarted between two opens gives the same answer; two workspaces get two servers.
func TestSameAnswerAfterRestart(t *testing.T) {
	w := newWorld(t)
	a, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	restarted := &List{}
	must(t, restarted.Register(Page{Name: "status", Kind: Vault, Content: threeNotes, Rule: HoldsAll{}}))
	b, err := Open(restarted, w.open(), Ask{Workspace: "ws"}, "status")
	must(t, err)
	c, err := Open(restarted, w.open(), Ask{Workspace: "other"}, "status")
	must(t, err)
	if a != b || c.Link == a.Link || len(w.servers.starts) != 2 {
		t.Errorf("answers %+v, %+v, %+v, starts %v; want the same answer twice and a second server", a, b, c,
			w.servers.starts)
	}
}

// An unknown page is refused with Q5 and names the page.
func TestUnknownPageIsRefused(t *testing.T) {
	w := newWorld(t)
	_, err := Open(w.list, w.open(), Ask{Workspace: "ws"}, "nosuch")
	refusal(t, err, "nosuch")
}

// D8: the file server answers its one file with the token, and 404 to anything else.
func TestFileServerServesOneFile(t *testing.T) {
	h := FileServer("cockpit", "k1", func() ([]byte, error) { return []byte(cockpitHTML), nil })
	for _, c := range []struct {
		method, target string
		code           int
	}{
		{"GET", "/cockpit.html?se-page=k1", 200},
		{"GET", "/cockpit.html", 404},
		{"GET", "/cockpit.html?se-page=k2", 404},
		{"GET", "/other.html?se-page=k1", 404},
		{"POST", "/cockpit.html?se-page=k1", 404},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.target, nil))
		if rec.Code != c.code {
			t.Errorf("%s %s: %d; want %d", c.method, c.target, rec.Code, c.code)
		}
		if c.code == 200 && (rec.Body.String() != cockpitHTML || rec.Header().Get("Content-Type") != "text/html; charset=utf-8") {
			t.Errorf("%s %s: %q %q; want the file as HTML", c.method, c.target, rec.Header(), rec.Body)
		}
	}
	_ = http.StatusOK
}
