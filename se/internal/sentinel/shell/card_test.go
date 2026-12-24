package shell

import (
	"errors"
	"testing"
)

// card is the front of a work item, as a body file or an inline body holds it.
const card = "---\ntemplate: work-item\nkind: tool\n---\n# XY1 A card\n"

// files is a fake workspace for the reader of body files.
func files(m map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if s, ok := m[p]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("not found")
	}
}

// TR1 (F56.a): a gh write of a card's body around se-flow's write path is refused with card.direct-write, from a body
// file, an inline body, a JSON input and a here-document; any other body passes.
func TestCardDirectWrite(t *testing.T) {
	r := Rules{Read: files(map[string]string{
		"card.md": card, "note.md": "A plain issue.\n", "/tmp/s/card.json": `{"body":"---\ntemplate: work-item\n---\n"}`,
	})}
	for _, c := range []struct {
		line string
		hit  bool
	}{
		{"gh issue edit 7 --body-file card.md", true},
		{"gh issue create --title XY1 -F card.md --label se:package", true},
		{"gh issue edit 7 --body-file=card.md", true},
		{"gh api -X PATCH repos/o/r/issues/7 -F body=@card.md", true},
		{"gh api repos/o/r/issues --input /tmp/s/card.json", true},
		{"gh api -X PATCH /repos/o/r/issues/7 --input /tmp/s/card.json", true},
		{"gh issue edit 7 --body-file - <<'EOF'\n---\ntemplate: work-item\n---\nEOF", true},
		{"gh issue create --title Fix --body-file note.md", false},
		{"gh issue edit 7 --body-file missing.md", false},
		{"gh issue comment 7 --body-file card.md", false},
		{"gh api repos/o/r/issues/7/comments -F body=@card.md", false},
		{"gh api repos/o/r/issues/7", false},
		{"node flow.html push 7 card.md", false},
		{"node flow.html new work-item card.md", false},
		{"cat card.md", false},
	} {
		vs := r.CheckAll(call("bash", c.line))
		hit := false
		for _, v := range vs {
			if v.Rule == CardGuard {
				hit = true
				if v.Allow || v.Cause == "" { // the manifest has the other texts: TestAFormHasTheTextsOfItsManifest
					t.Errorf("%q: the refusal lacks its cause: %+v", c.line, v)
				}
			}
		}
		if hit != c.hit {
			t.Errorf("%q: refused by card.direct-write %v; want %v (%+v)", c.line, hit, c.hit, vs)
		}
	}
	// Without a reader a body file is not judged; an inline body still is.
	if vs := (Rules{}).CheckAll(call("bash", "gh issue edit 7 --body-file card.md")); len(vs) != 0 {
		t.Errorf("no reader: %+v; want no refusal", vs)
	}
	if vs := (Rules{}).CheckAll(call("pwsh", "gh issue edit 7 --body 'template: work-item'")); len(vs) != 1 || vs[0].Rule != CardGuard {
		t.Errorf("an inline body: %+v; want card.direct-write", vs)
	}
}
