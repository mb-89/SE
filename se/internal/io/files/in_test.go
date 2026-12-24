package files

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// C36: the files of a folder in the repository are the same module, on that folder: In hands on every setting. A field that somebody
// adds is asked for here too.
func TestTheFilesOfAFolderKeepEverySetting(t *testing.T) {
	rules := filerules.Rules{Owners: filerules.Owners{"o/": "x"}, Local: []string{"l"}, Install: "/i", Own: []string{"/o"}, Home: "/h", Temp: "/t", Clone: "/c",
		Repo: "/r", Links: func(p string) string { return p }}
	fake := fakefiles.NewFake(rules)
	if err := fake.Seed("sub/a", nil); err != nil {
		t.Fatal(err)
	}
	fake.Repos, fake.Missing = map[string]bool{"/x": true}, []string{"/y"}
	fake.Link("/x/l", "/x/f")
	for _, c := range []struct {
		all sio.Files
		own []string // what names the folder; NoRepo stands for no repository, so it has none
	}{
		{Real{Root: t.TempDir(), Rules: rules, Clock: clock.NewFake(time.Now()), Memory: NewMemory(), patient: true, Private: true}, []string{"Root", "Repo", "NoRepo"}},
		{fake, []string{"base", "Repo", "NoRepo"}},
	} {
		in, err := c.all.(interface {
			In(string) (sio.Files, error)
		}).In("sub")
		if err != nil {
			t.Fatal(err)
		}
		same(t, reflect.Indirect(reflect.ValueOf(c.all)), reflect.Indirect(reflect.ValueOf(in)), c.own)
	}
}

// same checks that the fields of a and b are one, but for those in own, and that the case sets each: an empty one would show nothing.
func same(t *testing.T, a, b reflect.Value, own []string) {
	t.Helper()
	for i := range a.NumField() {
		f := a.Type().Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			same(t, a.Field(i), b.Field(i), own)
			continue
		}
		if slices.Contains(own, f.Name) {
			continue
		}
		if x, y := fmt.Sprintf("%#v", a.Field(i)), fmt.Sprintf("%#v", b.Field(i)); x != y || a.Field(i).IsZero() {
			t.Errorf("%s.%s is %.80s in the folder; want %.80s, and not empty", a.Type(), f.Name, y, x)
		}
	}
}
