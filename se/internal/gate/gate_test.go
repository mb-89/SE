package gate

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io"
	disk "se/internal/io/files"
	"se/internal/msg"
	"se/internal/resolve"
)

// Each method of a door asks the gate first. The others tell nothing of what a thing holds, or only of this machine and this call.
func TestEachMethodOfADoorAsksTheGate(t *testing.T) {
	no := errors.New("not named")
	may := func(Call) error { return no }
	at := place{}
	for _, d := range []struct {
		door any
		free string // the methods that ask nothing
	}{
		{git{nil, may}, ""},
		{files{nil, may, at}, "Folder Holder In Linked Owner Rel Within"},
		{system{nil, may}, "Abs Env Join Lines Lock Name Start Users"},
		{programs{nil, may}, "Detach File OnPath Terminal Tool Where"},
		{chats{nil, may}, "Answer Caller Door Event Folders Path SpawnDepth Starter Version WorkFolders"},
		{forge{nil, may}, ""},
	} {
		v := reflect.ValueOf(d.door)
		var free []string
		for i := range v.NumMethod() {
			if !refuses(v.Method(i), no) {
				free = append(free, v.Type().Method(i).Name)
			}
		}
		if strings.Join(free, " ") != d.free {
			t.Errorf("%T: the methods with no gate are %q, want %q", d.door, free, d.free)
		}
	}
}

// refuses says whether the method gives the error of the gate; a method with no gate reaches the door, which is nil here.
func refuses(m reflect.Value, no error) (asked bool) {
	defer func() { _ = recover() }()
	var in []reflect.Value
	for i := range m.Type().NumIn() {
		in = append(in, reflect.Zero(m.Type().In(i)))
	}
	for _, o := range m.Call(in) {
		if err, ok := o.Interface().(error); ok && errors.Is(err, no) {
			asked = true
		}
		if r, ok := o.Interface().(sio.Result); ok && strings.Contains(r.Stderr, no.Error()) {
			asked = true
		}
	}
	return asked
}

// A module gets what its manifest names. Another thing, or a change of a thing that it only reads, is refused with a number.
func TestAModuleGetsTheDoorsThatItNames(t *testing.T) {
	fs := disk.NewFake(disk.Rules{Install: "/h/.se", Home: "/h"})
	if err := errors.Join(fs.Seed("a.md", nil), fs.Seed("se.yaml", nil), fs.Seed("/h/.se/lock", nil)); err != nil {
		t.Fatal(err)
	}
	x := Through(sio.IO{Files: fs, Install: "/h/.se", Home: "/h"}, Of("demo", map[string]string{"project-files" + ReadOnly: "the texts"}))
	if _, err := x.Files.Read("a.md"); err != nil {
		t.Errorf("a read that the manifest names: %v", err)
	}
	_, settings := x.Files.Read("se.yaml")
	_, installed := x.Files.Read("/h/.se/lock")
	for thing, err := range map[string]error{"project-files": x.Files.Write("a.md", nil, ""), "se-yaml": settings, "installation": installed} {
		var r *msg.Refusal
		if !errors.As(err, &r) || r.ID != errid.ModuleDoorUnnamed || !strings.Contains(r.Cause, "the module demo ") || !strings.Contains(r.Cause, thing) {
			t.Errorf("%s, which the manifest does not name: %v", thing, err)
		}
	}
}

// Each module says of each thing what for, in one sentence with no end mark.
func TestEachThingHasItsSentence(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for thing, why := range m.IO {
			if len(strings.Fields(why)) < 2 || strings.HasSuffix(why, ".") {
				t.Errorf("%s: %s: %q", m.Element, thing, why)
			}
		}
	}
}
