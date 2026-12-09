package osdoor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionOf(t *testing.T) {
	for out, want := range map[string]string{
		"git version 2.43.0\n": "2.43.0", "vale version 3.30.0": "3.30.0", "1.13.6\n": "1.13.6",
		"vale version master": "", "": "",
	} {
		if got := versionOf(out); got != want {
			t.Errorf("%q: %q, want %q", out, got, want)
		}
	}
}

// A package is on the machine when its program answers with a version; a missing program is not in the list.
func TestRealPackages(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'vale version 3.9.1'\n"
	if err := os.WriteFile(filepath.Join(dir, "vale"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got, err := Real{}.Packages()
	if err != nil || len(got) != 1 || got["vale"] != "3.9.1" {
		t.Fatalf("%v %v", got, err)
	}
}
