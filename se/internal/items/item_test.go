package items

import (
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// Each request of the element with a newer major version is refused with Q5 (MSG1 G2), and so is a name that the element
// does not answer.
func TestContractItemsRefuseNewer(t *testing.T) {
	s := &Server{x: newIndex()}
	for _, name := range []string{IDsName, SinceName} {
		_, err := s.Ask(&msg.Request{V: msg.Version("request") + 1, Kind: name, Args: map[string]any{"ids": []string{"F1"}}, Actor: "agent", Session: "s-41"})
		if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
			t.Errorf("%s: the remedy %q", name, r.Remedy)
		}
	}
	_, err := s.Ask(&msg.Request{Kind: "items/none", Actor: "agent", Session: "s-41"})
	kit.Refused(t, err)
}
