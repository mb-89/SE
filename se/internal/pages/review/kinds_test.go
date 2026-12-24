package review

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
)

// A store that fails, or holds what SE cannot read, is said and never taken for a store without comments: the comments that are there
// stay, and those that came in are not lost in silence. A file that is not SE's harms nothing.
//
// serves: F59.c, IF5.a
func TestABrokenStoreIsSaid(t *testing.T) {
	less := today
	less.Nodes = []Node{today.Nodes[0], today.Nodes[2]}
	back := savedCopy(`"queue.md"`, snap, comment("c-ben-1", "Ben Okafor", "2026-12-14T10:00:00Z", "B", "n2", "second paragraph", "")) // its place is gone
	const ana, ben = "comments.ana-lima.json", "comments.ben-okafor.json"
	for _, c := range []struct{ act, file, holds, fails string }{ // the act that fails, or the file with what it holds, and who says so
		{"", "comments.txt", "x", ""}, {"", "comments.-.json", "x", ""}, {"", "old.json", "x", ""},
		{"list", "", "", "import shown"}, {"read " + ana, "", "", "import shown"}, {"", ana, "{", "import shown"},
		{"", ana, `{"version":1,"principal":"ana-lima","names":["Ben"],"comments":[],"decisions":[]}`, "import shown"},
		{"write " + ben, "", "", "import"}, {"read " + placesFile, "", "", "import"}, {"", placesFile, "{", "import"}, {"write " + placesFile, "", "", "import"},
	} {
		for name, ask := range map[string]func(in *Intake) error{
			"import": func(in *Intake) error { _, err := in.Import(less, [][]byte{back}); return err },
			"shown":  func(in *Intake) error { _, err := in.Shown(queue, func(string) bool { return true }); return err },
		} {
			in, s, n := rig()
			take(t, in, fixture(t, "ana-one.json"))
			if c.file != "" {
				s.files[c.file] = []byte(c.holds)
			}
			s.fail = c.act
			before := maps.Clone(s.files)
			err := ask(in)
			if fails := slices.Contains(strings.Fields(c.fails), name); (err != nil) != fails || fails && c.file == "" && !errors.Is(err, errDisk) || fails && !strings.Contains(err.Error(), c.file) {
				t.Errorf("%s, with %q and %q in %q: %v", name, c.act, c.holds, c.file, err)
			}
			if err != nil && !strings.HasPrefix(c.act, "write") && (!reflect.DeepEqual(before, s.files) || len(n.texts) != 1) {
				t.Errorf("%s, with %q and %q: it wrote %v and the notes %q", name, c.act, c.file, keys(s.files), n.texts)
			}
		}
	}
}

// island gives a copy with the whole comment model of a fixture, and with one more state.
func island(model []byte, state string) []byte {
	s := strings.Replace(string(model), `"states": [`, `"states": [`+state+",", 1)
	return []byte(`<html><script id="obs-comments" type="application/json" data-comment-island>` + s + `</script></html>`)
}

// Each kind of entry of a copy comes into the store as it was sent, is told in words with its item, and goes out again with the next copy;
// a comment whose note is closed goes out as resolved. The same copy again changes nothing. A reader with another way to write their name
// stays one reader.
//
// serves: F59.c, IF5.a
func TestACopyComesInWhole(t *testing.T) {
	in, s, n := rig()
	p := Page{Name: "queue", Items: queue.Items}
	model := bytes.Replace(fixture(t, "ana-all.json"), []byte(`"state": "resolved"`), []byte(`"state": "open"`), 1) // the reply waits too
	const file, reopen = "comments.ana-lima.json", `{"id":"s-ana-2","author":"Ana Lima","created":"2026-12-14T09:07:00Z","target":"c-ana-3","state":"open"}`
	r := doImport(t, in, p, island(model, reopen))
	want := []string{`n-1: Ana Lima on queue, at "Bless": The Bless button does nothing.`, "n-2: Ana Lima on queue, item PG3.1: Is this **really** open?",
		"n-3: Ana Lima replied on queue, item PG3.1: I meant the second one.", "n-4: Ana Lima on queue, item PG1.2: Wrong estimate.", "n-5: Ana Lima on queue: Same for all three.",
		`n-6: Ana Lima accepted what stands on queue, item PG3.1, at "paged".`, "n-7: Ana Lima reopened a comment on queue, item PG3.1: I meant the second one.",
		`Ana Lima resolved a comment on queue, at "Bless": The Bless button does nothing.`}
	if !slices.Equal(r.Said, want) || r.Added != 8 || len(n.texts) != 7 { // what is resolved waits for nobody
		t.Errorf("%+v\n%q\n%q", r, r.Said, n.texts)
	}
	var sent, stored map[string]any
	if json.Unmarshal(model, &sent) != nil || json.Unmarshal(s.files[file], &stored) != nil {
		t.Fatalf("%s", s.files[file])
	}
	if !reflect.DeepEqual(sent["comments"], stored["comments"]) || !reflect.DeepEqual(sent["decisions"], stored["decisions"]) || len(stored["states"].([]any)) != 2 {
		t.Errorf("stored %v\nsent %v", stored, sent)
	}
	files, err := in.Shown(p, func(note string) bool { return slices.Contains(n.texts[1:], note) })
	if out := strings.Replace(string(s.files[file]), `"state": "open"`, `"state": "resolved"`, 1); err != nil || len(files) != 1 || files["manifest."+file] != out {
		t.Errorf("%v\n%v\nwant %s", err, files, out)
	}
	writes := s.writes
	if r = doImport(t, in, p, island(model, reopen)); r.Same != 8 || r.Added+r.Changed+len(r.Said) != 0 || s.writes != writes {
		t.Errorf("again: %+v, %d writes", r, s.writes-writes)
	}
	if _, err = in.Import(p, [][]byte{island(bytes.Replace(model, []byte("d-ana-1"), []byte("d-ana-2"), 1), reopen)}); err == nil || !strings.Contains(err.Error(), "Ana Lima decides one target twice") || s.writes != writes {
		t.Errorf("a second decision on one place: %v", err)
	}
	doImport(t, in, today, savedCopy(`"queue.md"`, snap, strings.Replace(ana("c-ana-9", "n1"), "Ana Lima", "ana lima", 1)))
	var o lists
	if _ = json.Unmarshal(s.files[file], &o); !slices.Equal(o.Names, []string{"Ana Lima", "ana lima"}) || len(o.Comments) != 6 || len(s.files) != 1 {
		t.Errorf("%v: %v and %d comments", keys(s.files), o.Names, len(o.Comments))
	}
}

// Which version of an entry is taken: the later one, whether it lies in the store or in a copy, and in whatever order the copies come.
// An entry never goes over to another reader, and a reader whose name gives no file is refused.
//
// serves: F59.c
func TestTheLaterVersionIsTaken(t *testing.T) {
	at := func(day, text string) string {
		return strings.Replace(comment("c-ana-1", "Ana Lima", "2026-12-14T09:00:00Z", text, "n2", "", ""), `"state"`, `"modified":"2026-12-`+day+`T09:00:00Z","state"`, 1)
	}
	one := func(comment string) []byte { return savedCopy(`"queue.md"`, snap, comment) }
	for name, c := range map[string]struct {
		stored         string
		came           [][]byte
		text           string
		added, changed int
	}{
		"a late copy of an old page":      {at("16", "new"), [][]byte{one(at("15", "old"))}, "new", 0, 0},
		"two copies after the stored one": {at("14", "old"), [][]byte{one(at("16", "new")), one(at("15", "older")), one(ana("c-ana-2", "n1"))}, "new", 1, 1},
		"two copies of one time":          {ana("c-ana-2", "n1"), [][]byte{one(at("15", "first")), one(at("15", "second"))}, "second", 0, 1},
		"a time before the year 1":        {ana("c-ana-2", "n1"), [][]byte{one(strings.Replace(ana("c-ana-1", "n2"), "2026-12", "0000-12", 1))}, "Ana on n2", 1, 0},
		"the same in two copies":          {ana("c-ana-2", "n1"), [][]byte{one(at("15", "one")), one(at("15", "one"))}, "one", 1, 0},
	} {
		in, s, _ := rig()
		doImport(t, in, today, one(c.stored))
		r := doImport(t, in, today, c.came...)
		if !strings.Contains(string(s.files["comments.ana-lima.json"]), `"text": "`+c.text+`"`) || r.Added != c.added || r.Changed != c.changed {
			t.Errorf("%s: %+v\n%s", name, r, s.files["comments.ana-lima.json"])
		}
	}
	in, s, _ := rig()
	doImport(t, in, today, one(at("15", "hers")))
	model := string(fixture(t, "ana-all.json"))
	for what, c := range map[string][]byte{
		"the entry c-ana-1 is ana-lima's": one(strings.Replace(at("16", "his"), "Ana Lima", "Ben Ray", 1)),
		`the name "李" gives no file name`: one(strings.Replace(at("16", "x"), "Ana Lima", "李", 1)),
		`the name "王" gives no file name`: island([]byte(model), `{"id":"s-9","author":"王","created":"2026-12-14T09:07:00Z","target":"c-ana-3","state":"open"}`),
		`the name "張" gives no file name`: island([]byte(strings.Replace(model, `"reviewer": "Ana Lima"`, `"reviewer": "張"`, 1)), `{"id":"s-9","author":"Ana Lima","created":"2026-12-14T09:07:00Z","target":"c-ana-3","state":"open"}`),
	} {
		if _, err := in.Import(Page{Name: "queue"}, [][]byte{c}); err == nil || !strings.Contains(err.Error(), what) || s.writes != 1 {
			t.Errorf("%v; want a refusal with %q, and no write", err, what)
		}
	}
}

// What is already known is not written again, also when an old copy has another way to write the name, or a place is still gone. A state that
// changed is told with a note. Entries that fit in each copy, and make a circle with the stored ones, are refused.
//
// serves: F59.c
func TestACopyMeetsWhatIsStored(t *testing.T) {
	at := func(id, author, day, answers string) string {
		return strings.Replace(comment(id, author, "2026-12-14T09:00:00Z", "T", "n2", "", answers), `"state"`, `"modified":"2026-12-`+day+`T09:00:00Z","state"`, 1)
	}
	of := func(comments ...string) []byte { return savedCopy(`"queue.md"`, snap, comments...) }
	in, s, n := rig()
	doImport(t, in, today, of(at("c-1", "Ana Lima", "16", ""), at("c-2", "Ben Ray", "16", "c-1")))
	writes := s.writes
	if r := doImport(t, in, today, of(at("c-1", "ana lima", "15", ""))); s.writes != writes || r.Result != (Result{Same: 1}) {
		t.Errorf("an old copy: %+v and %d writes", r, s.writes-writes)
	}
	if _, err := in.Import(today, [][]byte{of(at("c-2", "Ben Ray", "15", ""), at("c-1", "Ana Lima", "17", "c-2"))}); err == nil || !strings.Contains(err.Error(), "reaches no root") || s.writes != writes {
		t.Errorf("a circle of replies: %v and %d writes", err, s.writes-writes)
	}
	gone := Page{Name: "queue", File: "queue.md", Nodes: today.Nodes[:1]}
	doImport(t, in, gone, of(at("c-1", "Ana Lima", "18", "")))
	writes = s.writes
	if r := doImport(t, in, gone, of(at("c-1", "Ana Lima", "18", ""))); len(r.Gone) != 1 || s.writes != writes {
		t.Errorf("the place is still gone: %+v and %d writes", r, s.writes-writes)
	}
	state := func(day, to string) []byte {
		return []byte(strings.Replace(string(of(at("c-1", "Ana Lima", "18", ""))), `"decisions":[]`,
			`"decisions":[],"states":[{"id":"s-1","author":"Ana Lima","created":"2026-12-`+day+`T09:00:00Z","target":"c-1","state":"`+to+`"}]`, 1))
	}
	doImport(t, in, today, state("18", "open"))
	told := len(n.texts)
	if r := doImport(t, in, today, state("19", "resolved")); len(n.texts) != told+1 || r.Changed != 1 {
		t.Errorf("a state that changed: %+v and %d notes", r, len(n.texts)-told)
	}
}

// Where a comment stands after its page changed: the target that is stored, and what SE remembers of a place that is gone. A place that
// is found again is gone no more.
//
// serves: F59.c, F59.d
func TestWhereACommentStands(t *testing.T) {
	page := func(nodes ...Node) Page { return Page{Name: "queue", File: "queue.md", Nodes: nodes} }
	n1, n2, n8 := today.Nodes[0], today.Nodes[1], Node{"n8", "Now " + today.Nodes[1].Text}
	in, s, _ := rig()
	for _, c := range []struct {
		name, target string
		p            Page
		want, places string
	}{
		{"nothing changed", `"node":"n2","quote":"second","start":4,"end":10`, today, `{"chapter":"queue","end":10,"node":"n2","quote":"second","start":4}`, ""},
		{"nobody knows the places", `"node":"n7"`, Page{Name: "queue"}, `{"chapter":"queue","node":"n7"}`, ""},
		{"it moved, and its quote is elsewhere in it", `"node":"n2","quote":"second","start":4,"end":10`, page(n1, n8), `{"chapter":"queue","node":"n8","quote":"second"}`, ""},
		{"its quote has other spaces", `"node":"n2","quote":"second  paragraph"`, page(n1, n8), `{"chapter":"queue","node":"n8","quote":"second  paragraph"}`, ""},
		{"it has no quote: the words of its paragraph", `"node":"n2"`, page(n1, n8), `{"chapter":"queue","node":"n8"}`, ""},
		{"it was written anew", `"node":"n2"`, page(n1, Node{"n9", "A second paragraph now says it."}), `{"chapter":"queue","node":"n9"}`, ""},
		{"gone", `"node":"n2","quote":"second"`, page(n1), `{"chapter":"queue","node":"n1","quote":"second"}`, `{"c-1":{"gone":true,"nearest":"n1"}}`},
		{"it moved after that", `"node":"n2","quote":"second"`, page(n8), `{"chapter":"queue","node":"n8","quote":"second"}`, `{}`},
		{"all of the page is gone", `"node":"n2","field":"why","quote":"second","start":4,"end":10`, page(), `{"chapter":"queue","quote":"second"}`, `{"c-1":{"gone":true,"nearest":""}}`},
		{"its paragraph is back", `"node":"n2","quote":"second"`, page(n1, n2), `{"chapter":"queue","node":"n2","quote":"second"}`, `{}`},
		{"a paragraph that no copy has", `"node":"n7","quote":"zebra"`, page(n1), `{"chapter":"queue","quote":"zebra"}`, `{"c-1":{"gone":true,"nearest":""}}`},
	} {
		doImport(t, in, c.p, savedCopy(`"queue.md"`, snap, strings.Replace(ana("c-1", "x"), `"node":"x"`, c.target, 1)))
		got, _ := json.Marshal(storedTarget(t, s, "comments.ana-lima.json", "c-1"))
		if places := strings.TrimSpace(string(s.files[placesFile])); string(got) != c.want || places != c.places {
			t.Errorf("%s: %s, places %s; want %s, %s", c.name, got, places, c.want, c.places)
		}
	}
}

// What a person reads after a copy came back: each line, whole. A copy that is refused before the import is named in the refusal of all.
//
// serves: F59.d, IF5.a
func TestTheAnswerOfAnImport(t *testing.T) {
	gone := comment("c-3", "Ana Lima", "2026-12-14T09:02:00Z", "C", "n3", "Third", "")
	m, _, _ := importer(map[string][]byte{"my copy (1).html": savedCopy(`"queue.md"`, snap, comment("c-2", "Ben Ray", "2026-12-14T09:01:00Z", "B", "n2", "second paragraph", ""), ana("c-1", "n1"), gone),
		"bare.html": savedCopy(`"queue.md"`, snap, ana("c-4", "n1")), "plan.html": marked("plan", savedCopy(`"queue.md"`, snap)), "none.html": []byte("<html></html>")})
	p := Page{Name: "queue", File: "queue.md", Nodes: []Node{{"n1", "First paragraph."}, {"n8", "The second paragraph is new."}}}
	m.Today = func(string) (Page, error) { return p, nil }
	one := map[string]any{"page": "queue", "file": "my copy (1).html"}
	read := func(args map[string]any) string {
		ms, err := m.Answer(ask(args))
		a := answerOf(t, ms, err)
		return a.Text + "\n" + strings.Join(a.Lines, "\n")
	}
	want := `took 1 of 1 copies of queue; authors: Ben Ray, Ana Lima
taken my copy (1).html: Ben Ray, Ana Lima
added 3, changed 0, same 0
n-1: Ana Lima on queue, at "First paragraph.": Ana on n1
n-2: Ana Lima on queue, at "Third": C
n-3: Ben Ray on queue, at "second paragraph": B
moved, the comment of Ben Ray on "second paragraph": it stands now at "The second paragraph is new."
place gone, of the comment of Ana Lima on "Third"; the nearest place is "First paragraph."
Each number is an open note, also where a reader resolved the comment. `
	if got := read(one); !strings.HasPrefix(got, want) {
		t.Errorf("%s\nwant %s", got, want)
	}
	p.Nodes = nil
	if got := read(one); !strings.Contains(got, "\nadded 0, changed 0, same 3\n") || !strings.HasSuffix(got, "the nearest place is the top of the page") {
		t.Errorf("the same copy again, and the page is empty: %s", got)
	}
	if got := read(map[string]any{"page": "queue", "files": "none.html bare.html my.html"}); !strings.Contains(got, "\nrefused none.html: the file holds 0 comment islands") ||
		!strings.Contains(got, "\nrefused my.html: cannot be read: file does not exist\ntaken bare.html: Ana Lima\n") {
		t.Error(got)
	}
	_, err := m.Answer(ask(map[string]any{"page": "queue", "files": "plan.html none.html"}))
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.HasPrefix(r.Cause, "no copy was taken (copy 1: the file holds 0") || !strings.HasSuffix(r.Cause, "(plan.html: is a copy of plan; expected a copy of queue)") ||
		r.Expectation != "saved copies of queue" || r.Remedy != "give the copies of this page, as the browser saved them" {
		t.Errorf("%+v", r)
	}
	// what is wrong with the store is no fault of the copies that came
	broken := newStore()
	broken.files["comments.kim.json"] = []byte("{")
	m.Intake.Store = broken
	if _, err = m.Answer(ask(one)); err == nil || !strings.Contains(err.Error(), "the stored comments comments.kim.json: ") {
		t.Errorf("a broken store: %v", err)
	}
}

// packed gives the data of a page as obs-html packs it, with off added to its checksum.
func packed(html string, off byte) string {
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	_ = json.NewEncoder(w).Encode(html)
	w.Close()
	b := gz.Bytes()
	b[len(b)-8] += off
	return `<script id="artifact-data">` + base64.StdEncoding.EncodeToString(b) + `</script>`
}

// The blocks of a copy are what a reader sees, whatever the page has around them; data that cannot be read gives the blocks of the page.
// What a reader gets of a document is its title, the name of its note, and its text.
//
// serves: F59.c, IF5.a
func TestTheBlocksOfACopyAndTheTextOfADocument(t *testing.T) {
	const p, row = `<p id="a">A &amp; <b>b</b></p>`, `<p data-node-id="t:row-1">Row</p>`
	a := []Node{{"a", "A & b"}}
	for page, want := range map[string][]Node{
		`<script id="s">var a</script><style id="t">b{}</style><div id="obs-comments">x</div>` + p: a, `<P ID="a">Never closed`: {{"a", "Never closed"}}, p + row: {{"t:row-1", "Row"}},
		p + `<script id="artifact-data">no base64!</script>`: a, p + `<script id="artifact-data">bm8gZ3ppcA==</script>`: a, p + `<script id="artifact-data">H4sIAAAAAAAA/w==</script>`: a,
		p + packed(row, 0): {{"t:row-1", "Row"}}, p + packed(row, 1): a, // the second one is broken at its end
	} {
		if got := snapshotNodes([]byte(page)); !slices.Equal(got, want) {
			t.Errorf("%s: %+v; want %+v", page, got, want)
		}
	}
	for _, c := range [][5]string{ // the file, its text, and the title, the name and the text of the page
		{"docs/Ärger (2).md", "\n\n# The [big] | pump \n\nText.\n", "The (big) / pump", "arger-2", "\nText.\n"},
		{"a.md", "---\ntitle: From the  fields\n---\nText.\n", "From the fields", "a", "```yaml\ntitle: From the  fields\n```\n\nText.\n"},
		{"李.md", "---\nowner: kim\n---\n#No title\n", "李", "document", "```yaml\nowner: kim\n```\n\n#No title\n"},
		{"a.md", "[x](b.md) ![[c|d]]\n ```\n[x](b.md)\n```\n[x](b.md#p)", "a", "a", "x d\n ```\n[x](b.md)\n```\nx"},
	} {
		p := Document(c[0], c[1])
		if v := p.Views[0]; p.Title != c[2] || v.Title != c[2] || v.Slug != c[3] || v.Body != howTo+c[4] {
			t.Errorf("%s %q:\n%q %q %q", c[0], c[1], p.Title, v.Slug, strings.TrimPrefix(v.Body, howTo))
		}
	}
}
