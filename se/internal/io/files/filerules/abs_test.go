package filerules

import "testing"

// CI1.1: a Windows path with a drive letter is absolute on every system: an install path in the home folder is the
// installation, never a path of the project.
func TestDrivePathIsAbsolute(t *testing.T) {
	r := Rules{Install: `D:\a\_temp\T\001/.se`, Repo: `D:\a\_temp\T\002`, Home: `D:\a\_temp\T\001`}
	for p, want := range map[string]area{
		`D:\a\_temp\T\001/.se/apm.lock`:   install,
		`D:\a\_temp\T\001\.se\bin\se.exe`: install,
		`D:/a/_temp/T/002/docs/x.md`:      repo,
	} {
		_, a, err := r.where(p)
		if err != nil || a != want {
			t.Errorf("%s: area %v, %v; want %v", p, a, err, want)
		}
	}
	if q, a, _ := r.where("docs/x.md"); a != repo || q != "docs/x.md" {
		t.Errorf("a relative path: %s %v", q, a)
	}
	if !Abs("c:/x") || Abs("x:") || Abs("ab/c") {
		t.Error("abs")
	}
}
