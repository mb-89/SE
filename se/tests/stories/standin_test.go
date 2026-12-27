package stories

import (
	"crypto/sha1"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The stand-in for GitHub of story 3.3 knows the folder of the flow tool: the main branch of each project holds the file of
// this repository. A flow tool that finds none there, or another one, takes itself for old and stops. No agent runs here.
func TestTheStandInHoldsTheFlowTool(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("the flow tool needs node")
	}
	const js = "./testdata/flow/github.js"
	tool, err := os.ReadFile("../../../.flow/flow.html")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(js); err != nil { // node loads it; read here too, a changed stand-in is a changed input of the test
		t.Fatal(err)
	}
	want := fmt.Sprintf("200 %x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(tool))), tool...))) // the name that Git gives a file
	const ask = `require('https').request('https://api.github.com/repos/mb-89/SE/contents/.flow?ref=main', { method: 'GET' }, (r) =>
		r.on('data', (b) => { const list = JSON.parse(b); console.log(r.statusCode, Array.isArray(list) ? list.find((f) => f.name === 'flow.html').sha : list.message); })).end()`
	state := "FLOW_GITHUB=" + filepath.Join(t.TempDir(), "github.json")
	run := func(args ...string) string {
		t.Helper()
		c := exec.Command(node, args...)
		c.Env = append(c.Environ(), state)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("node %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run(js, "new")
	// The issues that the tool names first say what they do, each something else, and the yes of each is for its text.
	says := map[string]string{}
	for _, n := range []string{"2558", "2777", "2512"} {
		got := run("--require", js, "-e", `const ask = (p, then) => require('https').request('https://api.github.com/repos/mb-89/SE/issues/`+n+`' + p, { method: 'GET' }, (r) => r.on('data', (b) => then(JSON.parse(b)))).end();
			ask('', (i) => ask('/comments', (c) => console.log(c[0].body.includes(require('crypto').createHash('sha256').update(i.body).digest('hex')), /^Outcome: .*$/m.exec(i.body)[0])));`)
		if other := says[got]; other != "" || !strings.HasPrefix(got, "true Outcome: ") {
			t.Errorf("issue %s: %s; the same as issue %q", n, got, other)
		}
		says[got] = n
	}
	if got := run("--require", js, "-e", ask); got != want {
		t.Errorf("the folder of the flow tool: %s, want %s", got, want)
	}
}
