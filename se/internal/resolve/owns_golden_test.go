package resolve_test

// The old tables of MOD1.5 are in testdata/tables.golden.json, written from files.Default, files.Local,
// checks/formats.json, items.Owners and the boundary check's door maps before they went.

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/resolve"
)

// label maps the old owner labels of files.Default to the modules (MOD1.5 P1).
var label = map[string]string{"E2 Session and state": "work", "E3 Guidance": "process", "E4 Registry and CLI": "shell",
	"E6 Checks": "checks", "ST1 Settings": "settings", "E7 Test selection": "checks", "E8 Land and release": "checks",
	"E9 Learning": "learn", "Agent binding": "agent"}

// oldTables reads the old tables.
func oldTables(t *testing.T) (old struct {
	Owners  map[string]string   `json:"owners"`
	Local   []string            `json:"local"`
	Formats map[string]string   `json:"formats"`
	Items   map[string]string   `json:"items"`
	Doors   map[string][]string `json:"doors"`
	NoDoor  map[string]string   `json:"nodoor"`
	Git     map[string]string   `json:"git"`
}) {
	t.Helper()
	b, err := os.ReadFile("testdata/tables.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &old); err != nil {
		t.Fatal(err)
	}
	return old
}

// T1 of MOD1.5 (card): the merged owns: give each path of the old tables its owner (by the mapping of P1), its
// format and its local flag; items/put's paths keep their modules. se.local.yaml, local with no owner before, is
// the settings module's now; the ledger of taken IDs (VC2.6) came later, vc's and local; so did the lock of the set of SE's own faults.
func TestOwnsKeepsTodaysTable(t *testing.T) {
	old := oldTables(t)
	got := resolve.BuiltinTable()
	want := map[string]string{"se.local.yaml": "settings", ".se/ids.local": "vc", ".se/faults": "checks",
		".se/modules/":       "install",                           // the editable components of one clone (ST1.7)
		".se/frozen/":        "sedoc",                             // the kept versions of the templates (PS2.3)
		"docs/manifest.md":   "work",                              // the list of the documents (Story 8)
		".se/scratch/":       "learn",                             // the one-off scripts of a session (F54.e)
		"docs/scripts/":      "learn",                             // and where they are kept
		".se/size.said.txt":  "work",                              // SE told the project's size
		"skills/.gitkeep":    "process",                           // the folder of a module's skills (PS6.1)
		".githooks/pre-push": "process", ".gitattributes": "work", // the hook of a push by hand (PS3.3)
		"review/":      "pages",   // the files of the pages (PG2.3)
		"docs/gates/":  "process", // the notes that the preparation of a gate settles (PS5.3)
		".se/issues/":  "process", // the text of the issue of a gate (PS5.2)
		".se/review/":  "process", // the pages of a gate without what is in the backlog (CK2.4)
		".se/settled/": "process"} // what the settled notes said
	for p, l := range old.Owners {
		want[p] = label[l]
	}
	want["se.yaml"], want[".se/sessions/"] = "settings", "settings" // the owner of the settings writes both layers
	if !reflect.DeepEqual(got.Owners, want) {
		t.Errorf("owners\n got  %v\n want %v", got.Owners, want)
	}
	old.Local = append(old.Local, ".se/ids.local", ".se/issues/", ".se/modules/", ".se/review/", ".se/settled/", ".se/size.said.txt", ".se/scratch/")
	old.Formats["docs/scripts/"] = "scripts/1"
	slices.Sort(old.Local)
	if !slices.Equal(got.Local, old.Local) {
		t.Errorf("local %v, want %v", got.Local, old.Local)
	}
	if !reflect.DeepEqual(got.Formats, old.Formats) {
		t.Errorf("formats %v, want %v", got.Formats, old.Formats)
	}
	if !reflect.DeepEqual(got.Items, old.Items) {
		t.Errorf("items %v, want %v", got.Items, old.Items)
	}
}

// T2 of MOD1.5 (card): the door map of the doors' module.yaml equals DoorOutside, NoDoor and GitDoors before the
// move.
func TestEachDoorKeepsItsThings(t *testing.T) {
	old := oldTables(t)
	got := resolve.BuiltinTable()
	if !reflect.DeepEqual(got.Doors, old.Doors) || !reflect.DeepEqual(got.NoDoor, old.NoDoor) || !reflect.DeepEqual(got.Git, old.Git) {
		t.Errorf("doors %v %v %v\nwant %v %v %v", got.Doors, got.NoDoor, got.Git, old.Doors, old.NoDoor, old.Git)
	}
}

// T3 of MOD1.5: two modules that own one path give a refusal that names both.
func TestPathOwnedTwice(t *testing.T) {
	a, _ := resolve.Parse("a/module.yaml", []byte("template: manifest/1\nelement: a\nshort: axx\nowns:\n  - {path: docs/x.md}\n"))
	b, _ := resolve.Parse("b/module.yaml", []byte("template: manifest/1\nelement: b\nshort: bxx\nowns:\n  - {path: docs/x.md}\n"))
	_, errs := resolve.Owns([]*resolve.Manifest{a, b})
	if len(errs) != 1 || errs[0].ID != errid.ResolveOwnsTwo || !strings.Contains(errs[0].Cause, "a and by b") {
		t.Errorf("errors %v; want one %s that names a and b", errs, errid.ResolveOwnsTwo)
	}
}
