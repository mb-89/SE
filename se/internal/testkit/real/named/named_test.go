package named

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
)

// one gives what Of says of a package with these test files.
func one(t *testing.T, files ...string) Package {
	t.Helper()
	in := map[string][]byte{
		"internal/testkit/real/real.go":     []byte("package real\n\nfunc Build() {}\n"),
		"internal/testkit/faults/faults.go": []byte("package faults\n\nimport \"os\"\n\nfunc Each() { _ = os.Getenv(\"SE_REAL\") }\n"),
		"internal/testkit/plain/plain.go":   []byte("package plain\n\nfunc Do() {}\n"),
		"internal/testkit/hub/hub.go":       []byte("package hub\n\nimport \"se/internal/testkit/real\"\n\nfunc Start() { real.Build() }\n"),
	}
	for i, f := range files {
		in["a/"+string(rune('a'+i))+"_test.go"] = []byte("package a\n\n" + f)
	}
	out, err := Of(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		return Package{}
	}
	if len(out) > 1 || out[0].Dir != "a" {
		t.Fatalf("packages: %+v", out)
	}
	return out[0]
}

// Q11: a test counts when it asks for the real modules itself, or through anything of its package or of the test kit.
func TestOfFindsEachWayToAsk(t *testing.T) {
	const plain = "\nfunc TestPlain(t *testing.T) { t.Log(1) }\n"
	for name, c := range map[string]struct {
		files []string
		want  []string
	}{
		"itself":         {[]string{"func TestA(t *testing.T) { if os.Getenv(\"SE_REAL\") != \"1\" { t.Skip() } }" + plain}, []string{"TestA"}},
		"LookupEnv":      {[]string{"func TestA(t *testing.T) { _, _ = os.LookupEnv(\"SE_REAL\") }" + plain}, []string{"TestA"}},
		"a helper":       {[]string{"func TestA(t *testing.T) { b(t) }" + plain, "func b(t *testing.T) { c(t) }", "func c(t *testing.T) { os.Getenv(\"SE_REAL\") }"}, []string{"TestA"}},
		"a method":       {[]string{"type w struct{}\nfunc (w) up() { os.Getenv(\"SE_REAL\") }\nfunc TestA(t *testing.T) { w{}.up() }" + plain}, []string{"TestA"}},
		"a variable":     {[]string{"var on = os.Getenv(\"SE_REAL\") == \"1\"\nfunc TestA(t *testing.T) { _ = on }" + plain}, []string{"TestA"}},
		"the kit":        {[]string{"import \"se/internal/testkit/real\"\nfunc TestA(t *testing.T) { real.Build() }" + plain}, []string{"TestA"}},
		"on top of it":   {[]string{"import h \"se/internal/testkit/hub\"\nfunc TestA(t *testing.T) { h.Start() }" + plain}, []string{"TestA"}},
		"another kit":    {[]string{"import \"se/internal/testkit/plain\"\nfunc TestA(t *testing.T) { plain.Do() }"}, nil},
		"only a word":    {[]string{"// SE_REAL=1\nfunc TestA(t *testing.T) { t.Log(\"SE_REAL=1\") }"}, nil},
		"another name":   {[]string{"func TestA(t *testing.T) { os.Getenv(\"SE_REAL_MODEL\") }"}, nil},
		"no test at all": {[]string{"func Testing(t *testing.T) { os.Getenv(\"SE_REAL\") }\nfunc TestMain(m *testing.M) { os.Getenv(\"SE_REAL\") }"}, nil},
	} {
		if got := one(t, c.files...); !slices.Equal(got.Tests, c.want) || got.Faults != nil {
			t.Errorf("%s: %+v, want %v", name, got, c.want)
		}
	}
	got := one(t, "import \"se/internal/testkit/faults\"\nfunc TestF(t *testing.T) { faults.Each() }\nfunc TestR(t *testing.T) { os.Getenv(\"SE_REAL\") }")
	if !slices.Equal(got.Tests, []string{"TestF", "TestR"}) || !slices.Equal(got.Faults, []string{"TestF"}) || Pattern(got.Tests) != "^(TestF|TestR)$" {
		t.Errorf("%+v", got)
	}
	if _, err := Of(map[string][]byte{"a/a_test.go": []byte("packag a")}); err == nil {
		t.Error("a file that is no Go gives no error")
	}
}

// Q11: in this repository each file with a test that reads the variable has a test in the list, and the job "work" leaves out
// a test by its name alone, so no other package has a test of that name.
func TestTheListOfThisRepository(t *testing.T) {
	files, tree := map[string][]byte{}, os.DirFS("../../../..")
	if err := fs.WalkDir(tree, ".", func(p string, _ fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".go") && !strings.Contains(p, "testdata/") {
			files[p], err = fs.ReadFile(tree, p)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pkgs, err := Of(files)
	if err != nil || len(pkgs) == 0 {
		t.Fatal(pkgs, err)
	}
	faults := 0
	for p, b := range files {
		dir := p[:max(strings.LastIndex(p, "/"), 0)]
		i := slices.IndexFunc(pkgs, func(g Package) bool { return g.Dir == dir })
		if strings.HasSuffix(p, "_test.go") && strings.Contains(string(b), "Getenv("+asks+")") && i < 0 {
			t.Errorf("%s asks for the real modules, and the list has no test of its package", p)
		}
		for _, g := range pkgs {
			for _, n := range g.Faults {
				if strings.Contains(string(b), "\nfunc "+n+"(") {
					if faults++; g.Dir != dir {
						t.Errorf("%s has a test %s, as %s has: the job work would leave out both; remedy: rename one", p, n, g.Dir)
					}
				}
			}
		}
	}
	if faults == 0 {
		t.Error("no test with faults found: this rule checks nothing")
	}
}
