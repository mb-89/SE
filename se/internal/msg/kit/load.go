package kit

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"sync"

	"go.yaml.in/yaml/v3"

	"se/internal/msg"
	"se/internal/resolve"
)

// store holds the recorded fixtures: fixtures/<type>/<name>.yaml.
//
//go:embed fixtures
var store embed.FS

// manifests is the fixture with the manifests built into SE, the default of registry/manifests. It has no file: each
// change of a module.yaml would change that file too, and two branches that do so could not merge.
const manifests = "item/manifests-built-into-se.yaml"

// built gives the messages of the fixture manifests, made from the module.yaml files. Those are a part of the binary, so one
// read does for all tests of a package.
var built = sync.OnceValues(func() (raws [][]byte, err error) {
	items, err := resolve.Value(resolve.Builtin())
	for _, it := range items {
		b, err := msg.Encode(it)
		if err != nil {
			return nil, err
		}
		raws = append(raws, b)
	}
	return raws, err
})

// Fixtures gives the path of every fixture, sorted, in the form "<type>/<name>.yaml".
func Fixtures() []string {
	out := []string{manifests}
	_ = fs.WalkDir(store, "fixtures", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && path.Ext(p) == ".yaml" {
			out = append(out, p[len("fixtures/"):])
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// Load reads the fixture at "<type>/<name>.yaml" and gives its messages: one, or each of a list. It fails the
// suite when the file is missing, or when a message is not one that a writer may send (msg.Decode refuses it).
func Load(t T, fixture string) []msg.Message {
	t.Helper()
	if fixture == manifests {
		raws, err := built()
		if err != nil {
			t.Fatalf("kit: the manifests built into SE give no fixture %s: %v", fixture, err)
		}
		return decode(t, raws, fixture)
	}
	return loadFrom(t, store, fixture)
}

// loadFrom reads a fixture from a store with a fixtures folder.
func loadFrom(t T, store fs.FS, fixture string) []msg.Message {
	t.Helper()
	data, err := fs.ReadFile(store, path.Join("fixtures", fixture))
	if err != nil {
		t.Fatalf("kit: no fixture %s: %v; add it under se/internal/msg/kit/fixtures/", fixture, err)
	}
	raws, err := messages(data)
	if err != nil {
		t.Fatalf("kit: the fixture %s is not YAML of a message or a list of messages: %v", fixture, err)
	}
	return decode(t, raws, fixture)
}

// decode gives the messages raws of the fixture, new ones at each call.
func decode(t T, raws [][]byte, fixture string) []msg.Message {
	t.Helper()
	var out []msg.Message
	for i, raw := range raws {
		m, err := msg.Decode(raw)
		if err != nil {
			t.Fatalf("kit: message %d of the fixture %s: %v", i+1, fixture, err)
		}
		out = append(out, m)
	}
	if len(out) == 0 {
		t.Fatalf("kit: the fixture %s holds no message", fixture)
	}
	return out
}

// messages turns YAML of one message or a list of messages into the JSON of each message.
func messages(data []byte) ([][]byte, error) {
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	list, ok := doc.([]any)
	if !ok {
		list = []any{doc}
	}
	var out [][]byte
	for _, m := range list {
		if _, ok := m.(map[string]any); !ok {
			return nil, fmt.Errorf("an entry is %T, not a mapping", m)
		}
		raw, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		out = append(out, raw)
	}
	return out, nil
}
