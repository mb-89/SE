package testsel

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// The tests of --mutate with the real go (SE_REAL=1), each in a repository of its own.

// realWorld is a committed module m with the files, and a function that runs a command in its folder.
func realWorld(t *testing.T, texts map[string]string) (doorset.IO, func(name string, args ...string) string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real go and git: set SE_REAL=1")
	}
	dir := t.TempDir()
	for p, s := range map[string]string{"se.yaml": "{}\n", ".gitignore": ".se/\n", "go.mod": "module m\n\ngo 1.24\n"} {
		texts[p] = s
	}
	for p, s := range texts {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	do := func(name string, args ...string) string {
		c := exec.Command(name, args...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v %s", name, args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	do("git", "init", "-q", "-b", "main")
	do("git", "add", ".")
	do("git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "start")
	g := &vcs.Real{Dir: dir}
	t.Cleanup(func() { _ = g.Close() })
	return doorset.IO{Clock: clock.Real{}, Programs: programs.Real{Dir: dir}, VCS: g,
		Files: files.Real{Root: dir, Rules: filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local}}}, do
}

// survivors gives the breaks of the package a that no test sees, as "<Func> <what>".
func survivors(t *testing.T, x doorset.IO) ([]string, Mutation) {
	t.Helper()
	o, err := Mutate(x, Ask{Names: []string{"a"}}, nil)
	if err != nil || len(o.Notes) != 0 {
		t.Fatalf("%+v %v", o, err)
	}
	var left []string
	for _, s := range o.Survivors {
		left = append(left, s.Func+" "+s.What)
	}
	return left, o
}

// A tested branch is caught, an untested one survives, a test that hangs on a break counts as caught, and a break that
// does not build is left out.
func TestRealMutate(t *testing.T) {
	x, do := realWorld(t, map[string]string{
		"a/a.go": "package a\n\ntype yes bool\n\nfunc odd() yes { return true }\n\n// Size sorts.\nfunc Size(n int) string {\n\tif n > 9 {\n\t\treturn \"big\"\n\t}\n" +
			"\tif n < 0 {\n\t\treturn \"below\"\n\t}\n\tif odd() {\n\t\treturn \"small\"\n\t}\n\treturn \"\"\n}\n",
		"a/a_test.go": "package a_test\n\nimport (\n\t\"testing\"\n\n\t\"m/a\"\n)\n\nfunc TestBig(t *testing.T) {\n\tif a.Size(10) != \"big\" {\n\t\tt.Fatal()\n\t}\n}\n\n" +
			"func TestSmall(t *testing.T) {\n\tif a.Size(1) != \"small\" {\n\t\tt.Fatal()\n\t}\n}\n"})
	left, o := survivors(t, x)
	if want := []string{"Size the condition is never true: n < 0"}; !slices.Equal(left, want) || o.Unbuilt == 0 || o.Later != 0 {
		t.Errorf("survivors %q, %+v; want %q", left, o, want)
	}
	if s := do("git", "status", "--porcelain"); s != "" {
		t.Errorf("the working tree: %s", s)
	}
}

// A break of a rule, or of a function that gives a path, acts on the copy of the tree: the working tree stays, and the
// break after it finds the files again, so it does not look caught.
func TestRealMutateTouchesACopy(t *testing.T) {
	x, do := realWorld(t, map[string]string{
		"a/testdata/in.txt": "in\n",
		"a/a.go": "package a\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n)\n\nfunc Folder() string { return os.Getenv(\"NOTES\") }\n\n" +
			"func Save(name string) error { return os.WriteFile(filepath.Join(Folder(), name), []byte(\"broken\"), 0o600) }\n\n" +
			"func Clean(dir string) {\n\tif filepath.Base(dir) != \"scratch\" {\n\t\treturn\n\t}\n\t_ = os.RemoveAll(filepath.Join(dir, \"testdata\"))\n}\n\n" +
			"func Late() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestSave(t *testing.T) {\n\tt.Setenv(\"NOTES\", t.TempDir())\n\tif err := Save(\"a.go\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n\n" +
			"func TestClean(t *testing.T) {\n\twd, _ := os.Getwd()\n\tClean(wd)\n}\n\n" +
			"func TestLate(t *testing.T) {\n\tif _, err := os.ReadFile(\"testdata/in.txt\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n\t_ = Late()\n}\n"})
	left, o := survivors(t, x)
	if s := do("git", "status", "--porcelain"); s != "" {
		t.Errorf("the working tree: %s", s)
	}
	if o.Caught != 0 {
		t.Errorf("%d caught, and no test checks anything: survivors %q", o.Caught, left)
	}
}

// Two runs of a test at once clash on its port. That is no caught break.
func TestRealMutateFixedPort(t *testing.T) {
	x, _ := realWorld(t, map[string]string{
		"a/a.go": "package a\n\nimport (\n\t\"net\"\n\t\"time\"\n)\n\nfunc Serve(slow bool) error {\n\tl, err := net.Listen(\"tcp\", \"127.0.0.1:34573\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tif slow {\n\t\ttime.Sleep(300 * time.Millisecond)\n\t}\n\tif err == nil {\n\t\ttime.Sleep(300 * time.Millisecond)\n\t}\n\treturn l.Close()\n}\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestServe(t *testing.T) {\n\tif err := Serve(true); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"})
	if left, o := survivors(t, x); o.Caught != 0 || o.Later != 0 {
		t.Errorf("%d caught, %d later; survivors %q", o.Caught, o.Later, left)
	}
}

// When the time ends before each test was seen, the next call goes on with the tests that are left.
func TestRealMutateGoesOn(t *testing.T) {
	tests := "package a\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n"
	for _, n := range strings.Fields("A B C D E F G H I J K L M N O P Q R S T U V W X") {
		tests += "\nfunc Test" + n + "(t *testing.T) {\n\ttime.Sleep(time.Second)\n\tif One() != 1 {\n\t\tt.Fatal()\n\t}\n}\n"
	}
	x, _ := realWorld(t, map[string]string{"a/a.go": "package a\n\nfunc One() int { return 1 }\n", "a/a_test.go": tests})
	t.Setenv("GOMAXPROCS", "2") // two tests at once
	var o Mutation
	calls := 0
	for ; o.Caught == 0 && calls < 9; calls++ {
		x.Clock = clock.NewFake(time.Now().Add(5*time.Second - mutateLimit)) // the call has 5 seconds, the build in them
		_, o = survivors(t, x)
	}
	if o.Caught != 1 || calls < 2 {
		t.Errorf("after %d calls: %+v; want the break caught, and not at once", calls, o)
	}
}

// What a stopped run left, a file of its copy and its programs' files, does no harm; a test that skips itself and a
// suite-only one are named, for they did not say what they see.
func TestRealMutateAfterAKill(t *testing.T) {
	x, _ := realWorld(t, map[string]string{
		"a/a.go":      "package a\n\nfunc One() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestSkips(t *testing.T) {\n\t_ = One()\n\tt.Skip(\"no db\")\n}\n",
		"a/s_test.go": "// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestSuite(t *testing.T) { _ = One() }\n"})
	for _, p := range []string{"tree/a/old_test.go", "7/a.go", "overlay.json"} {
		if err := x.Files.Write(mutateWork+p, []byte("package broken"), owner); err != nil {
			t.Fatal(err)
		}
	}
	_, o := survivors(t, x)
	if want := map[string]bool{"a::TestSkips": true, "a::TestSuite": true}; len(o.Survivors) != 1 || o.Survivors[0].Reached != 0 || len(o.NotAsked) != 2 || !o.NotAsked["a::TestSkips"] || !o.NotAsked["a::TestSuite"] {
		t.Errorf("%+v; want one survivor that no test gets to, and %v not asked", o, want)
	}
	if names, _ := x.Files.List(mutateDir); len(names) != 1 {
		t.Errorf("left in %s: %q", mutateDir, names)
	}
}

// The words of the real go at its time limit: the test that hangs and the one that did not start are not finished.
func TestRealPackageOverItsTime(t *testing.T) {
	x, _ := realWorld(t, map[string]string{"a/a_test.go": "package a\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestDone(t *testing.T) {}\n\n" +
		"func TestHangs(t *testing.T) { t.Run(\"x\", func(t *testing.T) { time.Sleep(time.Hour) }) }\n\nfunc TestLater(t *testing.T) {}\n"})
	const limit = "-timeout=1s"
	p := x.Programs.(programs.Real)
	p.Env = append(os.Environ(), "GOFLAGS="+limit)
	x.Programs, x.Env = p, map[string]string{RealVar: "1", "GOFLAGS": limit}
	o, err := All(x, []string{"a/a_test.go"}, "HEAD")
	const want = "the package a was stopped after 1s; 2 tests had not finished: TestHangs, TestLater; then ran TestHangs for 1s"
	if err != nil || !slices.Equal(o.OverTime, []string{want}) || o.Passed != 1 || o.Failed != 0 {
		t.Errorf("%d passed, %d failed, %q, %v; want 1, 0 and %q", o.Passed, o.Failed, o.OverTime, err, want)
	}
}
