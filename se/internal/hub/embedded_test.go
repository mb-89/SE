package hub

import (
	"testing"

	"se/internal/testkit/shipped"
)

// embedded gives the contracts of the default component list, or fails t.
func embedded(t testing.TB) Contracts {
	t.Helper()
	c, err := NewContracts(shipped.FS(), "/m")
	if err != nil {
		t.Fatal(err)
	}
	return c
}
