package releases

import (
	"slices"
	"testing"

	sio "se/internal/io"
)

func TestFake(t *testing.T) {
	var f sio.Releases = NewFake([]string{"7.2.0", "7.1.0"}, map[string][]string{"vale": {"3.10", "3.9"}})
	var _ sio.Releases = Real{}
	if se, _ := f.SE(); !slices.Equal(se, []string{"7.1.0", "7.2.0"}) {
		t.Fatalf("se %v", se)
	}
	if v, err := f.Package("vale"); err != nil || v != "3.10" {
		t.Fatalf("vale %q %v", v, err)
	}
	if v, err := f.Package("lefthook"); err != nil || v == "" {
		t.Fatalf("a default package %q %v", v, err)
	}
	if _, err := f.Package("nothing"); err == nil {
		t.Fatal("a package not on offer")
	}
}
