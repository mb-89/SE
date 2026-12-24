package module

import (
	"strings"
	"testing"

	"github.com/nats-io/nats.go/micro"
)

// F11.j, S9: each version that SE gives a module is one that NATS takes for its service, that of a component from a folder too. NATS
// itself judges it here: it reads the version before the group, which is wrong on purpose, so it needs no connection.
func TestNATSTakesTheVersionOfEachModule(t *testing.T) {
	for version, want := range map[string]string{"1.2.3": "1.2.3", "1.0.0+aaaaaaaa": "1.0.0+aaaaaaaa", "editable+5c7b7d8b": "0.0.0-editable+5c7b7d8b", "editable+00000000": "0.0.0-editable+00000000",
		"": "0.0.0", "(devel)": "0.0.0", "1.2": "0.0.0-1.2", "a b": "0.0.0", "v1.2.3": "0.0.0-v1.2.3"} {
		got := Semantic(version)
		if got != want {
			t.Errorf("%q: %q; want %q", version, got, want)
		}
		if _, err := micro.AddService(nil, micro.Config{Name: "x", Version: got, QueueGroup: "a b"}); err == nil || !strings.Contains(err.Error(), "queue group") {
			t.Errorf("%q: NATS refuses %q: %v", version, got, err)
		}
	}
}
