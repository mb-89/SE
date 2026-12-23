package testsel

import (
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
)

// se test --dry-run names what the same call would run, and starts no test. A test that passed on its inputs is not named again.
func TestDryRun(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: goList})
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	is := func(want string, args ...string) {
		t.Helper()
		if a := Test(x, append(args, "--dry-run"), nil); a.Kind != cli.Done || a.Result != want {
			t.Errorf("%v: %+v; want %q", args, a, want)
		}
	}
	is("1 Go test would run, and none ran\nb/b_test.go::TestB")
	is("2 Go tests would run, and none ran\na/a_test.go::TestA\na/a_test.go::TestA2", "a")
	p.Teach("go test -json -count=1 -run ^(TestB)$ m/b", sio.Result{Stdout: `{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`})
	if a := Test(x, nil, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "1 passed") {
		t.Fatalf("%+v", a)
	}
	is("0 Go tests would run, and none ran")
	if a := Test(x, []string{"--dry-run", "--update", "a"}, nil); a.Kind != cli.Refusal {
		t.Errorf("--dry-run with --update: %+v", a)
	}
}

// A long run names its slowest tests; a short one, and one with quick tests alone, names none.
func TestTheSlowestTests(t *testing.T) {
	o := Outcome{Took: 20 * time.Second}
	o.Tests = []Result{{ID: "a::A", took: 0.4}, {ID: "b::B", took: 3}, {ID: "c::C", took: 9}, {ID: "d::D", took: 2}, {ID: "e::E", took: 1}}
	if got := slowLine(o); len(got) != 1 || got[0] != "the slowest: c::C 9 s, b::B 3 s, d::D 2 s" {
		t.Errorf("%q", got)
	}
	o.Took = time.Second
	if got := slowLine(o); got != nil {
		t.Errorf("a short run: %q", got)
	}
}
