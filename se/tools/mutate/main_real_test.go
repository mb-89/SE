package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The tests of the program with the real go and git (SE_REAL=1), each in a repository of its own.

// broken commits a module m with the files, breaks the package a, and gives what mutate says.
func broken(t *testing.T, texts map[string]string) []string {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real go and git: set SE_REAL=1")
	}
	dir := t.TempDir()
	texts["go.mod"] = "module m\n\ngo 1.24\n"
	for p, s := range texts {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q", "-b", "main")
	git("add", ".")
	git("commit", "-qm", "start")
	var said []string
	if err := newWorld(dir, t.TempDir(), func(l string) { said = append(said, l) }).mutate([]string{"a"}, nil); err != nil {
		t.Fatal(err)
	}
	if s := git("status", "--porcelain"); s != "" {
		t.Errorf("the working tree: %s", s)
	}
	return said
}

// A tested branch is caught, an untested one is named, a test that hangs on a break counts as caught, and a break that
// does not build is left out.
func TestRealMutate(t *testing.T) {
	said := broken(t, map[string]string{
		"a/a.go": "package a\n\ntype yes bool\n\nfunc odd() yes { return true }\n\n// Size sorts.\nfunc Size(n int) string {\n\tif n > 9 {\n\t\treturn \"big\"\n\t}\n" +
			"\tif n < 0 {\n\t\treturn \"below\"\n\t}\n\tif odd() {\n\t\treturn \"small\"\n\t}\n\treturn \"\"\n}\n",
		"a/a_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\n\t\"m/a\"\n)\n\nfunc TestBig(t *testing.T) {\n\tif a.Size(10) != \"big\" {\n\t\tt.Fatal()\n\t}\n}\n\n" +
			"func TestSmall(t *testing.T) {\n\tif a.Size(1) != \"small\" {\n\t\tt.Fatal()\n\t}\n}\n"})
	if len(said) != 2 || !strings.Contains(said[0], "Size: the condition is never true: n < 0 (no test gets there)") || !strings.Contains(said[1], " 0 survived, 1 reached by no test, ") {
		t.Errorf("%q", said)
	}
}

// A break of a guard, or of a function that gives a path, acts on the copy of the tree, and the break after it does not
// look caught.
func TestRealMutateTouchesACopy(t *testing.T) {
	said := broken(t, map[string]string{
		"a/testdata/in.txt": "in\n",
		"a/a.go": "package a\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n)\n\nfunc Folder() string { return os.Getenv(\"NOTES\") }\n\n" +
			"func Save(name string) error { return os.WriteFile(filepath.Join(Folder(), name), []byte(\"broken\"), 0o600) }\n\n" +
			"func Clean(dir string) {\n\tif filepath.Base(dir) != \"scratch\" {\n\t\treturn\n\t}\n\t_ = os.RemoveAll(filepath.Join(dir, \"testdata\"))\n}\n\n" +
			"func Late() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestSave(t *testing.T) {\n\tt.Setenv(\"NOTES\", t.TempDir())\n\tif err := Save(\"a.go\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n\n" +
			"func TestClean(t *testing.T) {\n\twd, _ := os.Getwd()\n\tClean(wd)\n}\n\n" +
			"func TestLate(t *testing.T) {\n\tif _, err := os.ReadFile(\"testdata/in.txt\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n\t_ = Late()\n}\n"})
	if !strings.Contains(said[len(said)-1], " 0 caught, ") {
		t.Errorf("no test checks anything: %q", said)
	}
}

// Two runs of a test at once clash on its port. That is no caught break.
func TestRealMutateFixedPort(t *testing.T) {
	said := broken(t, map[string]string{
		"a/a.go": "package a\n\nimport (\n\t\"net\"\n\t\"time\"\n)\n\nfunc Serve(slow bool) error {\n\tl, err := net.Listen(\"tcp\", \"127.0.0.1:34573\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tif slow {\n\t\ttime.Sleep(300 * time.Millisecond)\n\t}\n\tif err == nil {\n\t\ttime.Sleep(300 * time.Millisecond)\n\t}\n\treturn l.Close()\n}\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestServe(t *testing.T) {\n\tif err := Serve(true); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"})
	if !strings.Contains(said[len(said)-1], " 0 caught, ") {
		t.Errorf("%q", said)
	}
}
