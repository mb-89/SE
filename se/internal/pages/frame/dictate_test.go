package frame

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PG16 T1: Dictate puts the dictation script once, before </body>; a page that has it stays as it is (IF4.g).
func TestDictateOnce(t *testing.T) {
	page := []byte("<html><body><p>x</p></body></html>")
	got := string(Dictate(page))
	if strings.Count(got, dictateMark) != 1 {
		t.Fatalf("the script is not there once:\n%s", got)
	}
	if !strings.HasSuffix(got, "</script></body></html>") {
		t.Errorf("the script is not right before </body>:\n%s", got[len(got)-80:])
	}
	if again := string(Dictate([]byte(got))); again != got {
		t.Error("a second Dictate changed the page")
	}
	if !strings.Contains(got, DictateJS) {
		t.Error("the page does not hold dictate.js as it is")
	}
	// A page without </body> gets the script at its end.
	if end := string(Dictate([]byte("<p>x</p>"))); !strings.HasSuffix(end, "</script>") {
		t.Errorf("no script at the end: %q", end)
	}
}

// PG16 T2: the golden comment page that the cockpit's page test T91 opens is Dictate of its source.
func TestDictateGolden(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "comment.html"))
	if err != nil {
		t.Fatal(err)
	}
	want := Dictate(src)
	golden := filepath.Join("testdata", "comment.dictated.html")
	if os.Getenv("SE_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v; remedy: SE_UPDATE_GOLDEN=1 se test", err)
	}
	if string(got) != string(want) {
		t.Error("the golden page differs from Dictate(comment.html); remedy: SE_UPDATE_GOLDEN=1 se test")
	}
}

// PG16 T3: a built page holds the dictation script, and it is no load from outside (IF4.g, F6).
func TestBuildAddsDictate(t *testing.T) {
	r := newRig(t)
	out, err := r.build(t)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), dictateMark) != 1 {
		t.Errorf("the built page does not hold the script once")
	}
	if loads := Offline(b); len(loads) > 0 {
		t.Errorf("the script loads from outside: %v", loads)
	}
}
