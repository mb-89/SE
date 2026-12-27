package guard_test

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// F29.a: what stands before a test command does not hide it: go's own -C, and a program that only starts the command.
func TestATestRunIsRefusedWhateverStartsIt(t *testing.T) {
	x := door(t, nil)
	_ = x.Files.(*files.Fake).Seed("work.sh", []byte("set -e\ngo -C se test ./...\n"))
	_ = x.Files.(*files.Fake).Seed("var.sh", []byte("M=pytest\npython -m $M\n"))
	_ = x.Files.(*files.Fake).Seed("sub/in.sh", []byte("go test ./...\n"))
	for _, line := range []string{
		"go -C se test ./...", "go -C=se test ./...", "go --C se test", "go -C $D test ./...", "go -C '' test", "go -C test test", "bash work.sh",
		"env X=1 go test", "X=1 go test", "(cd se && go test)", "time go test", "nice go test", "command go test", "npx --yes jest", "npx -y jest",
		"python -m pytest", "python3 -m pytest -q", "python3.12 -I -X dev -W error -m pytest", ".venv/bin/python -um pytest", "X=1 python -m pytest",
		"uv run pytest", "uv run -m pytest", "uv run --with x -p 3.12 --extra=a -- pytest -q", "uv --directory se run python -m pytest", "timeout 9 uv run env A=1 pytest", "T=pytest; uv run $T", "R=run; uv $R pytest", "bash var.sh", "uv --directory sub run bash in.sh", "uv run --directory=sub bash in.sh", "go -C sub tool test2json bash in.sh",
		"uv --preview-features x run --python-preference system pytest",
		"go tool test2json go test", "go -C se tool test2json -t -p a go test -v ./a",
	} {
		if a := call(t, x, line); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "tests.direct: ") || a.Note.Remedy != "se test" {
			t.Errorf("%s: %+v; want a refusal of tests.direct", line, a)
		}
	}
	for _, line := range []string{
		"go -C se vet ./...", "go -C se build ./...", "go help test", "go -C se version", "go -C test vet", "go vet -C test", "go -C se run ./cmd/x test",
		"echo go test", `git commit -m "go test"`, `grep -r "go test" .`,
		"python x.py -m pytest", "python -m pip install pytest", "python -m venv pytest", "python3 -X m pytest", "python -Xm pytest", "python -c pass -m pytest", "python -cpass -m pytest", "uv --directory sub run bash work.sh", "uv --directory /tmp/se run touch se.yaml",
		"uv run --with pytest python x.py", "uv run x.py pytest", "uv pip install pytest", "uv add run pytest", "uv run python x.py",
		"go tool test2json -p go test", "go tool test2json ./x.test -test.v=test2json", "go tool cover -func go test",
		"go", "go -C", "go -C se", "go ''", "'' go test", "uv", "uv run", "uv run --with", "uv run ''", "uv run $X", "uv --", "python", "python -m", "python -m ''", "python -", "python -X", "go tool", "go tool test2json", "go tool test2json -p",
	} {
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%s: %+v; want it to run", line, a)
		}
	}
	if a := call(t, x, `python -c "import os" -m pytest`); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "shell.inline-code") {
		t.Errorf("code of python: %+v", a)
	}
	args, _ := json.Marshal(map[string]string{"command": `uv run pytest -k "it's"; go -C se test`})
	if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "PowerShell", Cwd: "/w/proj", Chat: "c1", Args: string(args)}); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "tests.direct: ") {
		t.Errorf("in PowerShell: %+v", a)
	}
}

// An odd or a very long start takes no verdict away: with none, the line would pass. The door waits as long as a hook.
func TestNoStartHidesARule(t *testing.T) {
	x := door(t, nil)
	for _, first := range []string{"go -C; ", "go -C ''; ", "uv; ", "uv run; ", "uv run -p; ", "uv run ''; ", "uv -; ", "python -m; ", "python -; ", "python ''; ", "go tool test2json; ", "go tool test2json -p; ",
		strings.Repeat("uv run ", 30000) + "ls; ", strings.Repeat("go tool test2json ", 20000) + "ls; ", strings.Repeat("nice ", 50000) + "ls; ", "uv " + strings.Repeat("--a ", 60000) + "; ", "uv run " + strings.Repeat("-p x ", 40000) + "ls; ",
		"python " + strings.Repeat("-X a ", 40000) + "x.py; ", "uv run -" + strings.Repeat("v", 200000) + " ls; ", "go " + strings.Repeat("-C a ", 40000) + "vet; "} {
		a := call(t, x, first+"git push --no-verify origin work")
		if a.Kind != cli.Refusal || strings.HasPrefix(a.Note.Cause, "tests.direct") {
			t.Errorf("%.60q: %.300v", first, a)
		}
	}
}
