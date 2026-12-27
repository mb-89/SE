package testsel

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The test of a merge (tools/merge-test.sh) with a real shell and a real go, on a checkout whose se is a small program: it
// writes down what it got. It needs no SE_REAL: it reaches no network, no git and no agent, and the merge test itself, which
// clears SE_REAL, has to judge a change of the script.
// se: reads ../../../tools/merge-test.sh

// mergeScript is the script, from this folder.
const mergeScript = "../../../tools/merge-test.sh"

// smallSE writes its words and its environment to ../seen, and does what the file se/do says: "<exit> <counts>".
const smallSE = `package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	_, claude := exec.LookPath("claude")
	_, beside := exec.LookPath("beside")
	_ = os.WriteFile("../seen", []byte(strings.Join(os.Args[1:], " ")+"\n"+strings.Join(os.Environ(), "\n")+
		fmt.Sprintf("\nclaude found: %v\nbeside found: %v\n", claude == nil, beside == nil)), 0o644)
	b, _ := os.ReadFile("se/do")
	exit, counts, _ := strings.Cut(string(b), " ")
	if counts != "" {
		_ = os.MkdirAll(".se/results", 0o755)
		_ = os.WriteFile(".se/results/counts.txt", []byte(counts), 0o644)
	}
	n := 0
	fmt.Sscan(exit, &n)
	os.Exit(n)
}
`

const green = `{"ran":2,"passed":2,"failed":0,"not_run":1}`

// merges runs the line of the setting on a checkout with the files, and gives its exit code, the counts, what the small se
// saw and what was printed.
func merges(t *testing.T, files map[string]string, env ...string) (exit int, counts, seen, printed string) {
	t.Helper()
	const system = "/usr/bin:/bin" // a sealed run has only go on its PATH
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no /bin/sh on this machine")
	}
	golang, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go on the PATH")
	}
	top := t.TempDir()
	write := func(p, text string) {
		t.Helper()
		p = filepath.Join(top, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script, err := os.ReadFile(mergeScript)
	if err != nil {
		t.Fatal(err)
	}
	write("a checkout/tools/merge-test.sh", string(script))
	write("a checkout/se/go.mod", "module se\n\ngo 1.24\n")
	write("a checkout/se/cmd/se/main.go", smallSE)
	write("a checkout/se/do", "0 "+green)
	for p, text := range files {
		write("a checkout/"+p, text)
	}
	write("the agent/claude", "#!/bin/sh\n")
	write("the agent/beside", "#!/bin/sh\n")
	write("counts", `{"ran":9}`) // of a run before
	c := exec.Command("/bin/sh", "-c", "sh tools/merge-test.sh")
	c.Dir = filepath.Join(top, "a checkout")
	c.Env = append(append(os.Environ(), "PATH="+filepath.Join(top, "the agent")+":"+filepath.Dir(golang)+":"+system,
		"FLOW_BASE=abc", "FLOW_COMMIT=def", "FLOW_RESULT="+filepath.Join(top, "counts"),
		"SE_REAL=1", "SE_PAID=1", "SE_SUITE=1", "SE_REPLAY=1", "SE_CLAUDE=/x/claude"), env...)
	out, _ := c.CombinedOutput()
	b, _ := os.ReadFile(filepath.Join(top, "counts"))
	s, _ := os.ReadFile(filepath.Join(top, "seen"))
	return c.ProcessState.ExitCode(), strings.TrimSpace(string(b)), string(s), string(out)
}

// The se of the commit gets the base. It finds no agent, but the programs beside it, and no variable of SE asks for more.
func TestMergeTestRunsTheSeOfTheCommit(t *testing.T) {
	exit, counts, seen, out := merges(t, nil)
	if exit != 0 || counts != green || !strings.HasPrefix(seen, "test --since abc --counts\n") {
		t.Fatalf("exit %d, counts %s, saw %.80q\n%s", exit, counts, seen, out)
	}
	if !strings.Contains(seen, "claude found: false\nbeside found: true\n") {
		t.Errorf("the programs: %s", seen[strings.LastIndex(seen, "claude found"):])
	}
	for _, kv := range strings.Split(seen, "\n") {
		if (strings.HasPrefix(kv, "SE_") || strings.HasPrefix(kv, "FLOW_")) && kv != "SE_HUB_OFF=1" {
			t.Errorf("it got %s", kv)
		}
	}
}

func TestMergeTestTellsAFaultFromNoResult(t *testing.T) {
	const broken = `{"ran":1,"passed":0,"failed":1,"not_run":0}`
	const red = `{"ran":2,"passed":1,"failed":1,"not_run":0}`
	for name, c := range map[string]struct {
		files  map[string]string
		env    []string
		exit   int
		counts string
	}{
		"a test fails":           {map[string]string{"se/do": "1 " + red}, nil, 1, red},
		"a name is not there":    {map[string]string{"se/cmd/se/more.go": "package main\n\nvar x = gone\n"}, nil, 1, broken},
		"a package is not there": {map[string]string{"se/cmd/se/more.go": "package main\n\nimport _ \"se/gone\"\n"}, nil, 1, broken},
		"go.mod does not read":   {map[string]string{"se/go.mod": "module se\n\ngone 1\n"}, nil, 1, broken},
		"se gives no counts":     {map[string]string{"se/do": "0"}, nil, 5, ""},
		"se was killed":          {map[string]string{"se/do": "137 " + red}, nil, 137, ""},
		"no network":             {map[string]string{"se/go.mod": "module se\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n"}, []string{"GOPROXY=http://127.0.0.1:9", "GOFLAGS=-mod=mod"}, 5, ""},
		"no memory":              {map[string]string{"se/cmd/se/more.go": "package main\n\nvar x = \"fatal error: out of memory\" + gone\n", "se/cmd/se/out.go": "package main\n\n//line signal: killed.go:1\nvar y = gone\n"}, nil, 5, ""},
		"no base":                {nil, []string{"FLOW_BASE="}, 5, ""},
	} {
		if exit, counts, _, out := merges(t, c.files, c.env...); exit != c.exit || counts != c.counts {
			t.Errorf("%s: exit %d, counts %s; want %d, %s\n%s", name, exit, counts, c.exit, c.counts, out)
		}
	}
}
