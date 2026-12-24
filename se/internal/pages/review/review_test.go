package review

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"reflect"
	"sort"
	"strings"
	"testing"

	sio "se/internal/io/port"
	"se/internal/pages/frame"
)

// memStore is the store in memory; writes counts the writes.
type memStore struct {
	files  map[string][]byte
	writes int
	fail   string // the act that fails: "list", or "read" or "write" with the name of the file
}

var errDisk = errors.New("the disk is gone")

func newStore() *memStore { return &memStore{files: map[string][]byte{}} }

func (m *memStore) Read(name string) ([]byte, error) {
	b, ok := m.files[name]
	if m.fail == "read "+name {
		return nil, errDisk
	}
	if !ok {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	return b, nil
}

func (m *memStore) Write(name string, data []byte) error {
	if m.fail == "write "+name {
		return errDisk
	}
	m.writes++
	m.files[name] = append([]byte(nil), data...)
	return nil
}

func (m *memStore) List() ([]string, error) {
	if m.fail == "list" {
		return nil, errDisk
	}
	var out []string
	for k := range m.files {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

// notes is the notes fake: it keeps each text; fail makes the next adds fail.
type notes struct {
	texts []string
	fail  bool
}

func (n *notes) Add(text string) (string, error) {
	if n.fail {
		return "", errors.New("the notes store is gone")
	}
	n.texts = append(n.texts, text)
	return fmt.Sprintf("n-%d", len(n.texts)), nil
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(path.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var queue = Page{Name: "queue", Items: map[string]string{"pg3-1": "PG3.1", "pg1-2": "PG1.2"}}

func rig() (*Intake, *memStore, *notes) {
	s, n := newStore(), &notes{}
	return &Intake{Store: s, Notes: n}, s, n
}

// copyOf is a saved copy with the comments, decisions and states of one author's set.
func copyOf(t *testing.T, set []byte) []byte {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(set, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "names")
	m["files"] = json.RawMessage("[]")
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(`<html><body><script id="obs-comments" type="application/json" data-comment-island>` + string(b) + `</script></body></html>`)
}

func take(t *testing.T, in *Intake, set []byte) Result {
	t.Helper()
	r := doImport(t, in, queue, copyOf(t, set))
	return Result{Added: r.Added, Changed: r.Changed, Same: r.Same}
}

// R-1: the stored comments change no layout of the page.
func TestEveryPageKeepsItsLayout(t *testing.T) {
	p := frame.Page{Title: "Queue", Views: []frame.View{{Note: frame.Note{Slug: "queue", Title: "Queue"}}}}
	in, s, _ := rig()
	take(t, in, fixture(t, "ana-one.json"))
	files, err := feed(s)
	if err != nil {
		t.Fatal(err)
	}
	p.Files = files
	v, err := frame.Vault(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(v["manifest.md"], "layout: app") {
		t.Errorf("the manifest lost the app layout:\n%s", v["manifest.md"])
	}
}

// R-3: one comment gives one note and the author's overlay file.
func TestCommentBecomesNote(t *testing.T) {
	in, s, n := rig()
	res := take(t, in, fixture(t, "ana-one.json"))
	if res != (Result{Added: 1}) {
		t.Errorf("result %+v; want one added", res)
	}
	want := []string{"Outside comment, not checked. Ana Lima on queue, at \"Bless\": The Bless button does nothing."}
	if !reflect.DeepEqual(n.texts, want) {
		t.Errorf("notes %q; want %q", n.texts, want)
	}
	var o map[string]any
	if err := json.Unmarshal(s.files["comments.ana-lima.json"], &o); err != nil {
		t.Fatalf("the store has no overlay file of Ana: %v (%v)", err, keys(s.files))
	}
	if o["principal"] != "ana-lima" || o["version"] != float64(1) {
		t.Errorf("overlay %v; want principal ana-lima, version 1", o)
	}
}

// R-4: every kind of entry goes to the store and back unchanged.
func TestStoreRoundTrip(t *testing.T) {
	in, s, _ := rig()
	model := fixture(t, "ana-all.json")
	take(t, in, model)
	var sent, stored map[string]any
	if err := json.Unmarshal(model, &sent); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(s.files["comments.ana-lima.json"], &stored); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"comments", "decisions", "states"} {
		if !reflect.DeepEqual(sent[kind], stored[kind]) {
			t.Errorf("%s changed in the store:\nsent   %v\nstored %v", kind, sent[kind], stored[kind])
		}
	}
}

// R-5: the same model twice changes nothing the second time.
func TestRepostIsHarmless(t *testing.T) {
	in, s, n := rig()
	model := fixture(t, "ana-all.json")
	take(t, in, model)
	writes, added := s.writes, len(n.texts)
	res := take(t, in, model)
	if res != (Result{Same: 7}) || s.writes != writes || len(n.texts) != added {
		t.Errorf("a repost gives %+v, %d writes, %d notes; want 7 same, nothing new", res, s.writes-writes, len(n.texts)-added)
	}
}

// R-6: an author's own edit is a change; an id of another author is refused.
func TestOwnChangeStoredOtherRefused(t *testing.T) {
	in, s, n := rig()
	take(t, in, fixture(t, "ana-one.json"))
	edit := strings.Replace(string(fixture(t, "ana-one.json")), "does nothing.", "does nothing on a phone.", 1)
	res := take(t, in, []byte(edit))
	if res != (Result{Changed: 1}) {
		t.Errorf("an edit gives %+v; want one changed", res)
	}
	if last := n.texts[len(n.texts)-1]; last != "Outside comment, not checked. Ana Lima changed a comment on queue, at \"Bless\": The Bless button does nothing on a phone." {
		t.Errorf("the note of the change is %q", last)
	}
	before, writes := len(n.texts), s.writes
	steal := strings.NewReplacer("c-ben-1", "c-ana-1").Replace(string(fixture(t, "ben-one.json")))
	_, err := in.Import(queue, [][]byte{copyOf(t, []byte(steal))})
	var r *sio.Refused
	if !errors.As(err, &r) || !strings.Contains(r.Msg, "c-ana-1") || !strings.Contains(r.Msg, "remedy:") {
		t.Fatalf("an id of another author gives %v; want a refusal that names it", err)
	}
	if len(n.texts) != before || s.writes != writes {
		t.Error("a refused model added a note or wrote the store")
	}
}

// R-7: a copy with a set that obs would refuse is refused, and nothing is written.
func TestBadSetRefused(t *testing.T) {
	one := string(fixture(t, "ana-one.json"))
	for name, set := range map[string]string{
		"wrong version":       strings.Replace(one, `"version": 1`, `"version": 2`, 1),
		"unknown field":       strings.Replace(one, `"state": "open"`, `"state": "open", "colour": "red"`, 1),
		"bad state":           strings.Replace(one, `"state": "open"`, `"state": "done"`, 1),
		"bad time":            strings.Replace(one, `2026-12-14T09:00:00Z`, `yesterday`, 1),
		"reply to no comment": strings.Replace(one, `"target": {"chapter": "queue", "quote": "Bless"}`, `"inReplyTo": "c-none"`, 1),
		"no target":           strings.Replace(one, `"target": {"chapter": "queue", "quote": "Bless"}`, `"modified": "2026-12-14T09:00:00Z"`, 1),
	} {
		in, s, n := rig()
		_, err := in.Import(queue, [][]byte{copyOf(t, []byte(set))})
		var r *sio.Refused
		if !errors.As(err, &r) {
			t.Errorf("%s: %v; want a refusal", name, err)
			continue
		}
		if !strings.Contains(r.Msg, "remedy:") {
			t.Errorf("%s: the refusal %q names no remedy", name, r.Msg)
		}
		if len(s.files) != 0 || len(n.texts) != 0 {
			t.Errorf("%s: a refused copy wrote %v and added %q", name, keys(s.files), n.texts)
		}
	}
}

// R-8: a comment on an item's chapter or on its row names the item.
func TestCommentOnItem(t *testing.T) {
	in, _, n := rig()
	take(t, in, fixture(t, "ana-all.json"))
	want := []string{
		"Outside comment, not checked. Ana Lima on queue, at \"Bless\": The Bless button does nothing.",
		"Outside comment, not checked. Ana Lima on queue, item PG3.1: Is this **really** open?",
		"Outside comment, not checked. Ana Lima replied on queue, item PG3.1: I meant the second one.",
		"Outside comment, not checked. Ana Lima on queue, item PG1.2: Wrong estimate.",
		"Outside comment, not checked. Ana Lima on queue: Same for all three.",
		"Outside comment, not checked. Ana Lima accepted what stands on queue, item PG3.1, at \"paged\".",
	}
	if !reflect.DeepEqual(n.texts, want) {
		t.Errorf("notes:\n%s\nwant:\n%s", strings.Join(n.texts, "\n"), strings.Join(want, "\n"))
	}
}

// R-10: Feed gives one overlay file per author, named as obs names them.
func TestFeedGivesOverlayFiles(t *testing.T) {
	in, s, _ := rig()
	take(t, in, fixture(t, "ana-one.json"))
	take(t, in, fixture(t, "ben-one.json"))
	files, err := feed(s)
	if err != nil {
		t.Fatal(err)
	}
	if got := keys(files); !reflect.DeepEqual(got, []string{"manifest.comments.ana-lima.json", "manifest.comments.ben-okafor.json"}) {
		t.Fatalf("Feed gives %v", got)
	}
	var o struct {
		Version   int
		Principal string
		Names     []string
		Comments  []json.RawMessage
	}
	if err := json.Unmarshal([]byte(files["manifest.comments.ben-okafor.json"]), &o); err != nil {
		t.Fatal(err)
	}
	if o.Version != 1 || o.Principal != "ben-okafor" || !reflect.DeepEqual(o.Names, []string{"Ben Okafor"}) || len(o.Comments) != 1 {
		t.Errorf("overlay %+v", o)
	}
}

// R-11: a page built with Feed carries every stored comment in its vault.
func TestSnapshotCarriesStoredComments(t *testing.T) {
	in, s, _ := rig()
	take(t, in, fixture(t, "ana-all.json"))
	take(t, in, fixture(t, "ben-one.json"))
	files, err := feed(s)
	if err != nil {
		t.Fatal(err)
	}
	v, err := frame.Vault(frame.Page{Title: "Queue", Views: []frame.View{{Note: frame.Note{Slug: "queue", Title: "Queue"}}}, Files: files})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"c-ana-1", "c-ana-2", "c-ana-3", "c-ana-4", "c-ana-5", "d-ana-1", "s-ana-1", "c-ben-1"} {
		if !strings.Contains(v["manifest.comments.ana-lima.json"]+v["manifest.comments.ben-okafor.json"], `"`+id+`"`) {
			t.Errorf("the vault lacks %s", id)
		}
	}
}

func keys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// feed gives the stored comments of a page where each one still waits.
func feed(s Store) (map[string]string, error) {
	return (&Intake{Store: s}).Shown(queue, func(string) bool { return true })
}
