package part

import (
	"testing"

	"se/internal/sedoc"
	"se/std"
)

func pugh(t *testing.T) *sedoc.Template {
	t.Helper()
	tp, err := sedoc.Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}
