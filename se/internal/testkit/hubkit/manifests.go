package hubkit

import (
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
)

// Manifests is the fixture with the manifests built into SE, the default of registry/manifests. It has no file: each
// change of a module.yaml would change that file too, and two branches that do so could not merge.
const Manifests = "item/manifests-built-into-se.yaml"

// Load gives the messages of the fixture, new ones at each call: a recorded one (kit.Load), or Manifests, made from the module.yaml
// files. Each went through the bytes that a writer sends.
func Load(t T, fixture string) []msg.Message {
	t.Helper()
	if fixture != Manifests {
		return kit.Load(t, fixture)
	}
	items, err := resolve.Value(resolve.Builtin())
	if err != nil || len(items) == 0 {
		t.Fatalf("hubkit: the manifests built into SE give no fixture %s: %d items, %v", fixture, len(items), err)
	}
	var out []msg.Message
	for _, it := range items {
		b, err := msg.Encode(it)
		var m msg.Message
		if err == nil {
			m, err = msg.Decode(b)
		}
		if err != nil {
			t.Fatalf("hubkit: %s of the fixture %s: %v", it.Path, fixture, err)
		}
		out = append(out, m)
	}
	return out
}
