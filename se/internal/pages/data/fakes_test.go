package data

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/pages/frame"
)

// now is the fake clock's time in every test.
var now = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

// cockpitHTML stands for CP1's cockpit.html: one finished file.
const cockpitHTML = "<!doctype html>\n<html><head><title>Cockpit</title></head>\n<body><main>queue</main></body></html>\n"

// fakeServers is the programs module's detached start in memory.
type fakeServers struct {
	starts []string // "vault <manifest>" or "file <port> <file>"
	dead   map[Server]bool
	next   int
}

func (f *fakeServers) StartVault(manifest string) (Server, error) {
	f.starts = append(f.starts, "vault "+manifest)
	f.next++
	return Server{Port: 40000 + f.next, Token: fmt.Sprintf("t%d", f.next)}, nil
}

func (f *fakeServers) StartFile(port int, token, file string) (Server, error) {
	f.starts = append(f.starts, fmt.Sprintf("file %d %s", port, file))
	return Server{Port: port, Token: token}, nil
}

func (f *fakeServers) Alive(s Server) bool { return !f.dead[s] }

// fakeSidecar is the hub's memory of Pages' private state; it outlives a restart of Pages.
type fakeSidecar map[string]Server

func (f fakeSidecar) Get(k string) (Server, bool)  { s, ok := f[k]; return s, ok }
func (f fakeSidecar) Put(k string, s Server) error { f[k] = s; return nil }

type fakeClaims []string

func (f *fakeClaims) Claim(r string) error { *f = append(*f, r); return nil }

type fakeBrowser []string

func (f *fakeBrowser) Open(u string) error { *f = append(*f, u); return nil }

// fakeGit is .git/info/exclude in memory.
type fakeGit struct{ lines []string }

func (g *fakeGit) Exclude(p string) error {
	if !slices.Contains(g.lines, p) {
		g.lines = append(g.lines, p)
	}
	return nil
}

// world is one workspace's doors in memory.
type world struct {
	list    *List
	servers *fakeServers
	sidecar fakeSidecar
	claims  *fakeClaims
	browser *fakeBrowser
	vaults  map[string]map[string]string // dir -> files
	files   map[string][]byte            // the files door: written outputs and readable files
	git     *fakeGit
	clock   *clock.Fake
	cloud   bool
	tokens  int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{list: &List{}, servers: &fakeServers{dead: map[Server]bool{}}, sidecar: fakeSidecar{},
		claims: &fakeClaims{}, browser: &fakeBrowser{}, vaults: map[string]map[string]string{},
		files: map[string][]byte{"tools/cockpit/cockpit.html": []byte(cockpitHTML)}, git: &fakeGit{},
		clock: clock.NewFake(now)}
	must(t, w.list.Register(Cockpit("tools/cockpit/cockpit.html")))
	must(t, w.list.Register(Page{Name: "status", Kind: Vault, Content: threeNotes, Rule: HoldsAll{}}))
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// threeNotes is a page with one view and two items, each with a field.
func threeNotes(Ask) (frame.Page, error) {
	return frame.Page{Title: "Status", Views: []frame.View{{
		Note: frame.Note{Slug: "work", Title: "Work", Fields: map[string]any{"open": 2}, Body: "The work."},
		Items: []frame.Note{
			{Slug: "wp-12", Title: "WP-12", Fields: map[string]any{"state": "blessed"}, Body: "Twelve."},
			{Slug: "wp-14", Title: "WP-14", Fields: map[string]any{"state": "open"}, Body: "Fourteen."},
		}}}}, nil
}

func (w *world) open() OpenDoors {
	return OpenDoors{Servers: w.servers, Sidecar: w.sidecar, Claims: w.claims, Browser: w.browser,
		WriteVault: func(dir string, files map[string]string) error { w.vaults[dir] = files; return nil },
		State:      "/state", Cloud: w.cloud, CockpitPort: 47130,
		Token: func() string { w.tokens++; return fmt.Sprintf("k%d", w.tokens) }}
}

func (w *world) doors() Doors {
	return Doors{Build: fakeBuild,
		Read: func(p string) ([]byte, error) {
			b, ok := w.files[p]
			if !ok {
				return nil, fmt.Errorf("no file %s", p)
			}
			return b, nil
		},
		Write: func(p string, b []byte) error { w.files[p] = b; return nil },
		Git:   w.git, Clock: w.clock}
}

// fakeBuild stands for frame.Build: the vault's files, sorted, in one HTML file.
func fakeBuild(p frame.Page) ([]byte, error) {
	files, err := frame.Vault(p)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html><head><title>" + p.Title + "</title></head>\n<body>\n")
	for _, k := range slices.Sorted(maps.Keys(files)) {
		b.WriteString("<pre data-file=\"" + k + "\">" + files[k] + "</pre>\n")
	}
	b.WriteString("</body></html>\n")
	return []byte(b.String()), nil
}

// reviewFiles gives the paths written into review/.
func (w *world) reviewFiles() []string {
	var out []string
	for k := range w.files {
		if strings.HasPrefix(k, ReviewDir) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// errorsAs is errors.As, kept short for the table tests.
func errorsAs(err error, target any) bool { return errors.As(err, target) }
