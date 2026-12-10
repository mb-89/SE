package osdoor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionOf(t *testing.T) {
	for out, want := range map[string]string{
		"git version 2.43.0\n": "2.43.0", "git version 2.51.0.windows.1": "2.51.0", "1.13.6\n": "1.13.6",
		"git version master": "", "": "",
	} {
		if got := versionOf(out); got != want {
			t.Errorf("%q: %q, want %q", out, got, want)
		}
	}
}

// A package is on the machine when its program answers with a version; a missing program is not in the list.
// Git is the one package SE probes (CR-13 #828, #829).
func TestRealPackages(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'git version 2.43.0'\n"
	for _, p := range []string{"git", "vale", "lefthook"} { // vale and lefthook are no packages of SE (CR-13 #828, #829)
		if err := os.WriteFile(filepath.Join(dir, p), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	got, err := Real{}.Packages()
	if err != nil || len(got) != 1 || got["git"] != "2.43.0" {
		t.Fatalf("%v %v", got, err)
	}
}
