package guidance

import "testing"

func TestNext(t *testing.T) {
	if n := Next([]string{"0002-b.md", "0010-c.md", "README.md", "0011-d.txt", "x-1.md"}); n != 11 {
		t.Errorf("Next = %d, want 11", n)
	}
	if n := Next(nil); n != 1 {
		t.Errorf("Next(nil) = %d, want 1", n)
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Store state in commit trailers": "store-state-in-commit-trailers",
		"  Use C++ / Go?  ":              "use-c-go",
		"--":                             "",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}
