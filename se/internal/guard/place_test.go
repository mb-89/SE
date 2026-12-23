package guard_test

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/process/guards/shell"
	"se/internal/resolve"
)

// F54.e: a script that runs from the temp folder of the machine passes with one warning that names the scratch folder. A
// script of the project, of the scratch folder or of another repository gives none, nor does code that is no script file.
func TestScriptInTheTempFolderWarns(t *testing.T) {
	x, tree := outsideWorld(t, "{}\n")
	tree.Repos["/tmp/se/clone"] = false
	for line, want := range map[string]bool{
		"python3 -I /tmp/se/x.py":                  true,
		"bash /tmp/se/x.sh && python /tmp/se/y.py": true,
		"node /tmp/se/x.js --deep":                 true,
		"/tmp/se/x.sh":                             true,
		"cd /tmp/se && python x.py":                true,
		"pwsh -NoProfile -File /tmp/se/x.ps1":      true,
		"timeout 5 bash -x /tmp/se/run":            true,
		"python3 -I .se/scratch/x.py":              false,
		"python3 tools/x.py /tmp/se/in.py":         false,
		"python3 -m json.tool /tmp/se/a.json":      false,
		"python3 /tmp/se/clone/x.py":               false,
		"cat /tmp/se/x.py":                         false,
		"/tmp/se/bin/se check":                     false,
		"cp /tmp/se/x.py .se/scratch/ && ls":       false,
	} {
		args, _ := json.Marshal(map[string]string{"command": line})
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		said, _ := json.Marshal(a)
		if n := strings.Count(string(said), "sentinel rule scripts.scratch warns"); a.Kind != cli.Done || n > 1 || (n == 1) != want ||
			want && !strings.Contains(string(said), sio.ScratchDir) {
			t.Errorf("%s: warned %d times; want %v: %s", line, n, want, said)
		}
	}
}

// Each text that sends an agent to the scratch folder names the one folder.
func TestTextsNameTheScratchFolder(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range ms {
		for _, r := range m.Sentinel {
			for _, s := range []string{r.Expectation, r.Remedy} {
				if i := strings.Index(s, "scratch folder"); i >= 0 {
					n++
					if !strings.HasPrefix(s[i:], "scratch folder "+sio.ScratchDir) {
						t.Errorf("%s: %s", r.Name, s)
					}
				}
			}
		}
	}
	if n < 9 || !strings.Contains(shell.FileRoute, sio.ScratchDir) {
		t.Errorf("%d texts", n)
	}
}
