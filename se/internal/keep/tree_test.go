package keep

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// se: reads ../../../*.md ../../../stories ../../../use-cases ../../../requirements ../../../board-export ../../../prelim ../../../docs ../../../ch? ../../../*.yaml ../../../.github

// each gives every Markdown file and every YAML file of this repository to f, as it is, with the line ends of Windows, and with a mark of the
// byte order. name says which.
func each(t *testing.T, f func(name, text string)) {
	t.Helper()
	n := 0
	err := fs.WalkDir(os.DirFS("../../.."), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".git", ".se", "node_modules"}, d.Name()) {
			return fs.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") && !strings.HasSuffix(p, ".yaml") {
			return nil
		}
		b, err := os.ReadFile("../../../" + p)
		if err != nil {
			return err
		}
		n++
		s := LF(string(b))
		f(p, s)
		f(p+" (CRLF)", strings.ReplaceAll(s, "\n", "\r\n"))
		f(p+" (BOM)", BOM+s)
		return nil
	})
	if err != nil || n < 100 {
		t.Fatalf("%d files, %v", n, err)
	}
}

// Every document of this repository: a key set in it changes the lines of that key alone, a second time nothing, and the values read back.
func TestEveryDocumentKeepsItsText(t *testing.T) {
	refused, set := 0, 0
	each(t, func(name, text string) {
		f, ok := Cut([]byte(text))
		if string(f.Bytes()) != text {
			t.Errorf("%s: the parts are not the file", name)
		}
		head := f.Head
		if !ok {
			if head = text; strings.Contains(name, ".md") {
				return
			}
		}
		var was map[string]any
		if yaml.Unmarshal([]byte(head), &was) != nil || len(was) == 0 {
			return
		}
		once, err := Set([]byte(head), [2]string{"zz-one", "a: b # c"}, [2]string{"zz-two", "x"})
		if err != nil {
			refused++
			t.Logf("%s: %v", name, err)
			return
		}
		set++
		if again, err := Set(once, [2]string{"zz-one", "a: b # c"}, [2]string{"zz-two", "x"}); err != nil || string(again) != string(once) {
			t.Errorf("%s: a second time changes it: %v", name, err)
		}
		var left []string
		for _, l := range split(string(once)) {
			if !strings.HasPrefix(l, "zz-") {
				left = append(left, l)
			}
		}
		if got := strings.Join(left, ""); got != head && strings.TrimSuffix(got, EOL(head)) != head {
			t.Errorf("%s: another line changed", name)
		}
		var is map[string]any
		if err := yaml.Unmarshal(once, &is); err != nil || is["zz-one"] != "a: b # c" || is["zz-two"] != "x" || len(is) != len(was)+2 {
			t.Errorf("%s: it reads as %d keys, %v; want %d", name, len(is), err, len(was)+2)
		}
	})
	if refused > set/100 {
		t.Errorf("%d of %d are refused", refused, refused+set)
	}
	t.Logf("%d set, %d refused", set, refused)
}
