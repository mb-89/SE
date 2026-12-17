package review

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"reflect"
	"sort"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/pages/frame"
)

// memStore is the store in memory; writes counts the writes.
type memStore struct {
	files  map[string][]byte
	writes int
}

func newStore() *memStore { return &memStore{files: map[string][]byte{}} }

func (m *memStore) Read(name string) ([]byte, error) {
	b, ok := m.files[name]
	if !ok {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	return b, nil
}

func (m *memStore) Write(name string, data []byte) error {
	m.writes++
	m.files[name] = append([]byte(nil), data...)
	return nil
}

func (m *memStore) List() ([]string, error) {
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

func (n *notes) Add(text string) error {
	if n.fail {
		return errors.New("the notes store is gone")
	}
	n.texts = append(n.texts, text)
	return nil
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

func take(t *testing.T, in *Intake, model []byte) Result {
	t.Helper()
	res, err := in.Take(queue, model)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// R-1: the page's view keeps an app page's layout, and the stored comments change no layout.
func TestEveryPageKeepsItsLayout(t *testing.T) {
	p := frame.Page{Title: "Queue", Views: []frame.View{{Note: frame.Note{Slug: "queue", Title: "Queue"}}}}
	for _, view := range []string{"", "page"} {
		got, err := View(p, view)
		if err != nil {
			t.Fatal(err)
		}
		if got.Layout != "" {
			t.Errorf("view %q sets the layout %q; want the page's own", view, got.Layout)
		}
	}
	in, s, _ := rig()
	take(t, in, fixture(t, "ana-one.json"))
	files, err := Feed(s)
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

// R-2: the snapshot keeps the reader's view.
func TestSnapshotKeepsReadersView(t *testing.T) {
	p := frame.Page{Title: "Queue", Views: []frame.View{{Note: frame.Note{Slug: "queue", Title: "Queue"}}}}
	got, err := View(p, "document")
	if err != nil {
		t.Fatal(err)
	}
	v, err := frame.Vault(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(v["manifest.md"], "layout: paged") {
		t.Errorf("the document view is not paged:\n%s", v["manifest.md"])
	}
	_, err = View(p, "slides")
	var r *sio.Refused
	if !errors.As(err, &r) {
		t.Fatalf("an unknown view gives %v; want a refusal", err)
	}
	for _, want := range []string{`"slides"`, "expected page or document", "remedy:"} {
		if !strings.Contains(r.Msg, want) {
			t.Errorf("the refusal %q lacks %q", r.Msg, want)
		}
	}
}

// R-3: one comment gives one note and the author's overlay file.
func TestCommentBecomesNote(t *testing.T) {
	in, s, n := rig()
	res := take(t, in, fixture(t, "ana-one.json"))
	if res != (Result{Added: 1}) {
		t.Errorf("result %+v; want one added", res)
	}
	want := []string{"Outside comment, not checked. Ana Lima on queue: The Bless button does nothing."}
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
	if last := n.texts[len(n.texts)-1]; last != "Outside comment, not checked. Ana Lima changed a comment on queue: The Bless button does nothing on a phone." {
		t.Errorf("the note of the change is %q", last)
	}
	before, writes := len(n.texts), s.writes
	steal := strings.NewReplacer("c-ben-1", "c-ana-1").Replace(string(fixture(t, "ben-one.json")))
	_, err := in.Take(queue, []byte(steal))
	var r *sio.Refused
	if !errors.As(err, &r) || !strings.Contains(r.Msg, "c-ana-1") || !strings.Contains(r.Msg, "remedy:") {
		t.Fatalf("an id of another author gives %v; want a refusal that names it", err)
	}
	if len(n.texts) != before || s.writes != writes {
		t.Error("a refused model added a note or wrote the store")
	}
}

// R-7: a model obs would refuse is refused, and nothing is written.
func TestBadModelRefused(t *testing.T) {
	one := string(fixture(t, "ana-one.json"))
	for name, model := range map[string]string{
		"no JSON":             "not json",
		"wrong version":       strings.Replace(one, `"version": 1`, `"version": 2`, 1),
		"no names":            strings.Replace(one, `"names": ["Ana Lima"],`, ``, 1),
		"author not in names": strings.Replace(one, `"author": "Ana Lima"`, `"author": "Ben Okafor"`, 1),
		"unknown field":       strings.Replace(one, `"state": "open"`, `"state": "open", "colour": "red"`, 1),
		"bad state":           strings.Replace(one, `"state": "open"`, `"state": "done"`, 1),
		"bad time":            strings.Replace(one, `2026-12-14T09:00:00Z`, `yesterday`, 1),
		"reply to no comment": strings.Replace(one, `"target": {"chapter": "queue", "quote": "Bless"}`, `"inReplyTo": "c-none"`, 1),
		"no target":           strings.Replace(one, `"target": {"chapter": "queue", "quote": "Bless"}`, `"modified": "2026-12-14T09:00:00Z"`, 1),
	} {
		in, s, n := rig()
		_, err := in.Take(queue, []byte(model))
		var r *sio.Refused
		if !errors.As(err, &r) {
			t.Errorf("%s: %v; want a refusal", name, err)
			continue
		}
		if !strings.Contains(r.Msg, "remedy:") {
			t.Errorf("%s: the refusal %q names no remedy", name, r.Msg)
		}
		if len(s.files) != 0 || len(n.texts) != 0 {
			t.Errorf("%s: a refused model wrote %v and added %q", name, keys(s.files), n.texts)
		}
	}
}

// R-8: a comment on an item's chapter or on its row names the item.
func TestCommentOnItem(t *testing.T) {
	in, _, n := rig()
	take(t, in, fixture(t, "ana-all.json"))
	want := []string{
		"Outside comment, not checked. Ana Lima on queue: The Bless button does nothing.",
		"Outside comment, not checked. Ana Lima on queue, item PG3.1: Is this **really** open?",
		"Outside comment, not checked. Ana Lima replied on queue, item PG3.1: I meant the second one.",
		"Outside comment, not checked. Ana Lima on queue, item PG1.2: Wrong estimate.",
		"Outside comment, not checked. Ana Lima on queue: Same for all three.",
		"Outside comment, not checked. Ana Lima accepted a change on queue, item PG3.1.",
		"Outside comment, not checked. Ana Lima resolved a comment on queue.",
	}
	if !reflect.DeepEqual(n.texts, want) {
		t.Errorf("notes:\n%s\nwant:\n%s", strings.Join(n.texts, "\n"), strings.Join(want, "\n"))
	}
}

// R-9: an entry missing from the author's next model leaves the store, with no note.
func TestDeleteLeavesStoreWithoutNote(t *testing.T) {
	in, s, n := rig()
	take(t, in, fixture(t, "ana-all.json"))
	before := len(n.texts)
	res := take(t, in, fixture(t, "ana-one.json"))
	if res != (Result{Same: 1, Deleted: 6}) {
		t.Errorf("result %+v; want 1 same, 6 deleted", res)
	}
	if len(n.texts) != before {
		t.Errorf("a delete added notes: %q", n.texts[before:])
	}
	if strings.Contains(string(s.files["comments.ana-lima.json"]), "c-ana-2") {
		t.Error("the deleted comment is still in the store")
	}
}

// R-10: Feed gives one overlay file per author, named as obs names them.
func TestFeedGivesOverlayFiles(t *testing.T) {
	in, s, _ := rig()
	take(t, in, fixture(t, "ana-one.json"))
	take(t, in, fixture(t, "ben-one.json"))
	files, err := Feed(s)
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
	files, err := Feed(s)
	if err != nil {
		t.Fatal(err)
	}
	p, err := View(frame.Page{Title: "Queue", Views: []frame.View{{Note: frame.Note{Slug: "queue", Title: "Queue"}}}, Files: files}, "document")
	if err != nil {
		t.Fatal(err)
	}
	v, err := frame.Vault(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"c-ana-1", "c-ana-2", "c-ana-3", "c-ana-4", "c-ana-5", "d-ana-1", "s-ana-1", "c-ben-1"} {
		if !strings.Contains(v["manifest.comments.ana-lima.json"]+v["manifest.comments.ben-okafor.json"], `"`+id+`"`) {
			t.Errorf("the vault lacks %s", id)
		}
	}
}

// dir is a served folder: the files obs-html serve writes.
type dir map[string][]byte

func (d dir) List(p string) ([]string, error) {
	var out []string
	for k := range d {
		if path.Dir(k) == p {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (d dir) Read(p string) ([]byte, error) { return d[p], nil }

// R-12: a served comments file reaches the intake; unchanged, it changes nothing.
func TestServedFileReachesIntake(t *testing.T) {
	in, _, n := rig()
	d := dir{"srv/comments.ana-lima.json": fixture(t, "ana-one.json"), "srv/queue.html": []byte("<html>"), "srv/answers.json": []byte("{}")}
	sv := Served{Dir: "srv", Files: d, Intake: in}
	res, err := sv.Poll(queue)
	if err != nil {
		t.Fatal(err)
	}
	if res != (Result{Added: 1}) || len(n.texts) != 1 {
		t.Errorf("the first poll gives %+v and %d notes; want one added", res, len(n.texts))
	}
	res, err = sv.Poll(queue)
	if err != nil || res != (Result{Same: 1}) || len(n.texts) != 1 {
		t.Errorf("an unchanged file gives %+v, %v, %d notes; want nothing new", res, err, len(n.texts))
	}
}

// R-13: a failed note leaves the store unchanged, so the repost adds the note.
func TestNoteFailureKeepsStore(t *testing.T) {
	in, s, n := rig()
	n.fail = true
	if _, err := in.Take(queue, fixture(t, "ana-one.json")); err == nil {
		t.Fatal("a failed note gives no error")
	}
	if len(s.files) != 0 {
		t.Fatalf("the store was written: %v", keys(s.files))
	}
	n.fail = false
	if res := take(t, in, fixture(t, "ana-one.json")); res != (Result{Added: 1}) || len(n.texts) != 1 {
		t.Errorf("the repost gives %+v and %d notes; want one added", res, len(n.texts))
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
