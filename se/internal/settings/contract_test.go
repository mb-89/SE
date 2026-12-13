package settings

import (
	"bytes"
	"encoding/json"
	"flag"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// The contract tests of the instance settings for ST1.1 (verification.md: install/record 3, registry/manifests 3,
// settings/effective 3). Run `go test ./internal/settings -update` after a change of a built-in manifest: it writes
// the default fixture of settings/effective again.

const (
	instance       = "settings"
	defaultFixture = "settings/all-defaults-from-manifests.yaml"
)

var update = flag.Bool("update", false, "write the fixture "+defaultFixture+" from the built-in manifests")

// harness is a writer on a fake hub.
type harness struct {
	h *fakehub.Hub
	w Writer
}

func fakeWriter(t *testing.T, files fs.FS, session []Override) *harness {
	t.Helper()
	h := fakehub.New(t, instance)
	if files == nil {
		files = fstest.MapFS{}
	}
	return &harness{h, Writer{Port: h.Port(), Project: files, Session: func() []Override { return session }}}
}

// write writes settings/effective and gives what a reader reads.
func (x *harness) write(t *testing.T) []*msg.Settings {
	t.Helper()
	probs, err := x.w.Write()
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(probs) > 0 {
		t.Errorf("Write: problems %v", probs)
	}
	v := x.h.Read(Name)
	if !v.Provided {
		t.Fatalf("settings/effective is not provided after Write")
	}
	var out []*msg.Settings
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			t.Fatalf("settings/effective holds a %T", m)
		}
		out = append(out, s)
	}
	return out
}

// builtinDefaults writes the value with only the inputs of the default: the built-in manifests, the default install
// record, no se.yaml and no session.
func builtinDefaults(t *testing.T) []*msg.Settings {
	t.Helper()
	x := fakeWriter(t, nil, nil)
	x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
	return x.write(t)
}

// C1, install/record: no writer answers; the reader gets the default, not provided, and does not fail.
func TestContractInstallReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("install/record")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if _, err := Params(sio.Value{Name: "registry/manifests"}, v); err != nil {
		t.Errorf("Params on the default record: %v", err)
	}
}

// C2, install/record: the reader takes example "an update is out" (MSG1 Expects).
func TestContractInstallReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given("install/record", "item/an-update-is-out.yaml")
	v, err := h.Port().Read("install/record")
	if err != nil || !v.Provided {
		t.Fatalf("Read: %+v %v", v, err)
	}
	ps, err := Params(sio.Value{Name: "registry/manifests"}, v)
	if err != nil || len(ps) == 0 {
		t.Errorf("Params: %v %v; want a component key per installed component", ps, err)
	}
	kit.Expects(t, func(m msg.Message) error {
		_, err := Params(sio.Value{}, sio.Value{Name: "install/record", Messages: []msg.Message{m}, Provided: true})
		return err
	}, "item/an-update-is-out.yaml", "fields")
}

// C3, install/record: the example message with v: 2 is refused with Q5.
func TestContractInstallRefusesNewer(t *testing.T) {
	_, err := ReadItemRaw(kit.Newer(t, "item/an-update-is-out.yaml"))
	kit.Refused(t, err)
}

// C4, registry/manifests: the reader gets the default (the built-in manifests), not provided, and does not fail.
func TestContractManifestsReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("registry/manifests")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if ps, err := Params(v, sio.Value{}); err != nil || len(ps) == 0 {
		t.Errorf("Params on the default: %d %v; want the built-in parameters", len(ps), err)
	}
}

// C5, registry/manifests: the reader takes example "se -h" (the manifests of the installed SE; MSG1 Expects).
func TestContractManifestsReadsTheExample(t *testing.T) {
	kit.Expects(t, func(m msg.Message) error {
		_, err := Params(sio.Value{Name: "registry/manifests", Messages: []msg.Message{m}, Provided: true}, sio.Value{})
		return err
	}, "item/manifests-built-into-se.yaml", "fields")
}

// C6, registry/manifests: the example message with v: 2 is refused with Q5.
func TestContractManifestsRefusesNewer(t *testing.T) {
	_, err := ReadItemRaw(kit.Newer(t, "item/manifests-built-into-se.yaml"))
	kit.Refused(t, err)
}

// C7, settings/effective: writes example "a session setting". The cfg/set of the example is ST1.2; here the session
// layer holds what it sets.
func TestContractWritesExampleASessionSetting(t *testing.T) {
	x := fakeWriter(t, nil, []Override{{Key: "finding.no-example", Value: "warn", By: "person"}})
	x.h.Given("registry/manifests", "item/registry-finding-no-example.yaml")
	ss := x.write(t)
	s := find(t, ss, "finding.no-example")
	if s.Value != "warn" || s.Origin != "session" || s.By != "person" {
		t.Errorf("then: %+v; want warn, session, by person", s)
	}
	invariant(t, ss)
	kit.Sends(t, s, "settings/a-session-setting.yaml")
}

// C8, settings/effective: with only the inputs of the default, the value equals the default.
func TestContractWritesTheDefault(t *testing.T) {
	ss := builtinDefaults(t)
	if *update {
		writeFixture(t, ss)
	}
	want := kit.Load(t, defaultFixture)
	if len(want) != len(ss) {
		t.Fatalf("%d settings, the default has %d; run go test ./internal/settings -update", len(ss), len(want))
	}
	for i, w := range want {
		if a, b := comparable(t, ss[i]), comparable(t, w); !bytes.Equal(a, b) {
			t.Errorf("setting %d differs from the default; run go test ./internal/settings -update\n got %s\nwant %s", i, a, b)
		}
	}
}

// C9, settings/effective: the kit checks every message the instance writes, and the invariant holds.
func TestContractWritesWithinTheInvariant(t *testing.T) {
	files := fstest.MapFS{ProjectFile: {Data: []byte("guard:\n  no-example:\n    value: \"off\"\n    why: old requirements\nplan.deadline: 2027-03-01\n")}}
	x := fakeWriter(t, files, []Override{{Key: "finding.no-example", Value: "warn", By: "person"}})
	x.h.Given("registry/manifests", "item/manifests-built-into-se.yaml")
	ss := x.write(t)
	invariant(t, ss)
	for _, s := range ss {
		kit.Sends(t, s, defaultFixture)
	}
}

// invariant is the invariant of settings/effective: a set keyed by key; a guard away from the default has a why.
func invariant(t *testing.T, ss []*msg.Settings) {
	t.Helper()
	seen := map[string]bool{}
	for _, s := range ss {
		if seen[s.Key] {
			t.Errorf("two settings with the key %s", s.Key)
		}
		seen[s.Key] = true
		if err := s.Check(); err != nil {
			t.Errorf("%s: %v", s.Key, err)
		}
		if len(s.Key) > 6 && s.Key[:6] == "guard." && s.Origin != "default" && s.Why == "" {
			t.Errorf("%s is %v from %s with no why", s.Key, s.Value, s.Origin)
		}
	}
}

func comparable(t *testing.T, m msg.Message) []byte {
	t.Helper()
	s, ok := m.(*msg.Settings)
	if !ok {
		t.Fatalf("the default holds a %T", m)
	}
	c := *s
	c.Stamp = msg.Stamp{}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func writeFixture(t *testing.T, ss []*msg.Settings) {
	t.Helper()
	var list []any
	for _, s := range ss {
		b, err := msg.Encode(s)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		delete(v, "at") // the hub's stamp
		list = append(list, v)
	}
	var out bytes.Buffer
	out.WriteString("# settings/effective, the default: every parameter of the built-in manifests at its default, with no\n")
	out.WriteString("# se.yaml and no session. Written by go test ./internal/settings -update (ST1.1); do not edit it by hand.\n")
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(list); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("../msg/kit/fixtures/"+defaultFixture, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Fatalf("wrote %s; run the tests again without -update", defaultFixture)
}
