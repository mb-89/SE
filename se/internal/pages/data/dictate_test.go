package data

import (
	"bytes"
	"testing"

	"se/internal/pages/frame"
)

// F-9 (PG2.3, IF4.g): a page gets the dictation once, and it loads nothing from outside.
func TestDictateOnce(t *testing.T) {
	w := newWorld(t)
	page := []byte("<!doctype html>\n<html><head></head><body><main>\n<textarea></textarea><script>'</body>'</script></main></body></html>")
	must(t, w.list.Register(Page{Name: "form", Kind: Ready, Rule: HoldsAll{}, Bytes: func(Ask, map[string]string) ([]byte, error) { return page, nil }}))
	r, err := Snapshot(w.list, w.doors(), Ask{}, "form", nil)
	must(t, err)
	b := w.files[r.Path]
	if n := bytes.Count(b, []byte(`id="se-dictate"`)); n != 1 {
		t.Errorf("%d scripts", n)
	}
	if again := Dictate(b); !bytes.Equal(again, b) {
		t.Error("a second call adds a second script")
	}
	if loads := frame.Offline(b); len(loads) > 0 {
		t.Errorf("it loads %v", loads)
	}
	if !bytes.Contains(b, []byte(" UTC</p>\n</main>")) || !bytes.HasSuffix(b, []byte("</script>\n</body></html>")) {
		t.Errorf("the page:\n%s", b)
	}
}
