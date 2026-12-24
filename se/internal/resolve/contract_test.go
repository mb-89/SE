package resolve_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/testkit/golden"
	"se/internal/testkit/hubkit"
)

// The contract tests of registry/manifests for its writer (contracts.md, process). hubkit makes the default fixture from
// the built-in manifests, so a change of a module.yaml needs no other file. The recorded value of one manifest is TestTheRecordedValue.

func builtinValue(t *testing.T) []*msg.Item {
	t.Helper()
	fsys, root := resolve.Builtin()
	if fsys == nil {
		t.Fatal("Builtin gives no manifests")
	}
	items, err := resolve.Value(fsys, root)
	if err != nil {
		t.Fatalf("the built-in manifests give no value: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("the value registry/manifests is empty")
	}
	return items
}

// invariant is the invariant of registry/manifests: a set of items keyed by path, each with the lists commands,
// help and parameters in its fields.
func invariant(t *testing.T, items []*msg.Item) {
	t.Helper()
	seen := map[string]bool{}
	for _, it := range items {
		if seen[it.Path] {
			t.Errorf("two items with the key %s", it.Path)
		}
		seen[it.Path] = true
		if err := kit.Check(t, it); err != nil {
			t.Errorf("%s: %v", it.Path, err)
		}
		for _, f := range []string{"commands", "help", "parameters"} {
			if _, ok := it.Fields[f].([]any); !ok {
				t.Errorf("%s: fields.%s is %T, want a list", it.Path, f, it.Fields[f])
			}
		}
	}
}

// C1: Writes example "se -h": the value holds a message that meets then and the invariant.
func TestWritesExampleSeH(t *testing.T) {
	items := builtinValue(t)
	invariant(t, items)
	with := 0
	for _, it := range items {
		// then: [string]: fields: commands: [_, ...]. MOD1.2: a module may declare only its ports.
		cmds, _ := it.Fields["commands"].([]any)
		ports, _ := it.Fields["ports"].(map[string]any)
		door, _ := it.Fields["door"].(map[string]any) // MOD1.5: a door folder declares only its door
		if len(cmds) > 0 {
			with++
		} else if len(ports) == 0 && door == nil {
			t.Errorf("%s declares no command, no port and no door", it.Path)
		}
	}
	if with < 9 {
		t.Errorf("%d modules declare commands; se -h needs those of the nine elements with commands", with)
	}
}

// C2: Writes the default: with only the inputs of the default, the value equals the default, which went over the hub.
func TestWritesTheDefault(t *testing.T) {
	items := builtinValue(t)
	want := hubkit.Load(t, hubkit.Manifests)
	if len(want) != len(items) {
		t.Fatalf("%d items, the default has %d", len(items), len(want))
	}
	for i, w := range want {
		wi, ok := w.(*msg.Item)
		if !ok {
			t.Fatalf("the default holds a %T", w)
		}
		if a, b := comparable(t, items[i]), comparable(t, wi); !bytes.Equal(a, b) {
			t.Errorf("item %d differs from the default\n got %s\nwant %s", i, a, b)
		}
	}
}

// The value of testdata/example.yaml, whole, as testdata/example.golden.json records it: a change of the code that makes a value
// shows here.
func TestTheRecordedValue(t *testing.T) {
	items, err := resolve.Value(fstest.MapFS{"sample.yaml": {Data: example(t)}}, "se/internal/resolve/testdata")
	if err != nil || len(items) != 1 {
		t.Fatalf("%d items, %v", len(items), err)
	}
	var got bytes.Buffer
	if err := json.Indent(&got, comparable(t, items[0]), "", "  "); err != nil {
		t.Fatal(err)
	}
	got.WriteByte('\n')
	const file = "testdata/example.golden.json"
	if golden.Renew() {
		if err := os.WriteFile(file, got.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, _ := os.ReadFile(file)
	if !bytes.Equal(got.Bytes(), want) {
		t.Errorf("the value differs from %s; remedy: %s\n got %s\nwant %s", file, golden.Remedy(t), got.Bytes(), want)
	}
}

// C3: Writes within the invariant: the kit checks every message the instance writes.
func TestWritesWithinTheInvariant(t *testing.T) {
	items, want := builtinValue(t), hubkit.Load(t, hubkit.Manifests)
	invariant(t, items)
	for _, it := range items {
		kit.Like(t, it, hubkit.Manifests, want)
	}
}

// comparable gives an item as JSON without the hub's stamp.
func comparable(t *testing.T, it *msg.Item) []byte {
	t.Helper()
	c := *it
	msg.SetStamp(&c, msg.Stamp{})
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
