package sedoc

import (
	"bytes"
	"strings"
	"testing"
)

func transport(t *testing.T) any { return pugh(t).Valid["transport.json"] }

// T5 (SET1.1): home to instance to home is byte for byte the same for every example.
func TestHomeCanonical(t *testing.T) {
	tp := pugh(t)
	for name, v := range tp.Valid {
		d := Doc{Template: tp.Ref(), ID: strings.TrimSuffix(name, ".json"), State: Complete, Instance: v}
		home, err := tp.Home(d)
		if err != nil {
			t.Fatal(err)
		}
		back, err := ReadHome(home)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		again, _ := tp.Home(back)
		if !bytes.Equal(home, again) {
			t.Errorf("%s: home to instance to home differs:\n%s\n---\n%s", name, home, again)
		}
		if Hash(back.Instance) != Hash(v) {
			t.Errorf("%s: the instance changed on the way", name)
		}
	}
}

// T6 (SET1.1, card): every example, home to HTML to home, is byte for byte the same.
func TestHomeHTMLHome(t *testing.T) {
	tp := pugh(t)
	for name, v := range tp.Valid {
		d := Doc{Template: tp.Ref(), ID: strings.TrimSuffix(name, ".json"), State: Complete, Instance: v}
		home, _ := tp.Home(d)
		read, _ := ReadHome(home)
		page, _, err := tp.Render(read)
		if err != nil {
			t.Fatal(err)
		}
		pulled, err := Pull(page)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		again, _ := tp.Home(pulled)
		if !bytes.Equal(home, again) {
			t.Errorf("%s: home to HTML to home differs:\n%s\n---\n%s", name, home, again)
		}
	}
	// A value that holds </script> or <!-- stays in the data block and comes back.
	d := Doc{Template: tp.Ref(), ID: "x", State: Draft, Instance: map[string]any{"title": "a </script><!-- <script> b"}}
	page, _, _ := tp.Render(d)
	if bytes.Count(page, []byte("</script")) != 1 || bytes.Contains(page, []byte("<!--")) {
		t.Error("the data block lets </script or <!-- through")
	}
	if back, err := Pull(page); err != nil || Hash(back.Instance) != Hash(d.Instance) {
		t.Errorf("pull: %v", err)
	}
}

// A field may hold a block of code: the home reads back whole.
func TestAFieldHoldsABlockOfCode(t *testing.T) {
	tp := pugh(t)
	v := clone(transport(t)).(map[string]any)
	v["title"] = "Run\n```sh\nse test\n```\nthen look"
	home, err := tp.Home(Doc{Template: tp.Ref(), ID: "x", State: Draft, Instance: v})
	if err != nil {
		t.Fatal(err)
	}
	if d, err := ReadHome(home); err != nil || Hash(d.Instance) != Hash(v) {
		t.Errorf("the home reads as another document: %v\n%s", err, home)
	}
}
