package hub

import "testing"

// embedded gives the contracts built into se, or fails t.
func embedded(t testing.TB) Contracts {
	t.Helper()
	c, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	return c
}
