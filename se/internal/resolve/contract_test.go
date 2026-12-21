package resolve_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
)

// The contract tests of registry/manifests for its writer (contracts.md, process). Run `go test ./internal/registry
// -update` after a change of a built-in manifest: it writes the default fixture again.

const defaultFixture = "item/manifests-built-into-se.yaml"

// SE_WRITE_FIXTURES=1 is the same as -update: se test takes no flags.
var update = flag.Bool("update", os.Getenv("SE_WRITE_FIXTURES") == "1", "write the fixture "+defaultFixture+" from the built-in manifests")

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

// C2: Writes the default: with only the inputs of the default, the value equals the default.
func TestWritesTheDefault(t *testing.T) {
	items := builtinValue(t)
	if *update {
		writeFixture(t, items)
	}
	want := kit.Load(t, defaultFixture)
	if len(want) != len(items) {
		t.Fatalf("%d items, the default has %d; run go test ./internal/resolve -update", len(items), len(want))
	}
	for i, w := range want {
		wi, ok := w.(*msg.Item)
		if !ok {
			t.Fatalf("the default holds a %T", w)
		}
		if a, b := comparable(t, items[i]), comparable(t, wi); !bytes.Equal(a, b) {
			t.Errorf("item %d differs from the default; run go test ./internal/resolve -update\n got %s\nwant %s", i, a, b)
		}
	}
}

// C3: Writes within the invariant: the kit checks every message the instance writes.
func TestWritesWithinTheInvariant(t *testing.T) {
	items := builtinValue(t)
	invariant(t, items)
	for _, it := range items {
		kit.Sends(t, it, defaultFixture)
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

func writeFixture(t *testing.T, items []*msg.Item) {
	t.Helper()
	var list []any
	for _, it := range items {
		b, err := msg.Encode(it)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		list = append(list, v)
	}
	var out bytes.Buffer
	out.WriteString("# registry/manifests, the default: the manifests built into SE. Written by\n")
	out.WriteString("# go test ./internal/resolve -update; do not edit it by hand.\n")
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
