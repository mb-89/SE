package guard_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// F29.a: a test run in a script that the line writes and runs, or runs from a file, is a test run by hand too. An agent
// wrote work.sh with go test -count=1 ./... and ran bash work.sh, as the remedy of shell.long-text says.
func TestATestRunInAScriptIsRefused(t *testing.T) {
	x := door(t, nil)
	tree := x.Files.(*files.Fake)
	for p, text := range map[string]string{
		"work.sh":          "#!/bin/bash\nset -e\ncd se\ngo test -count=1 ./...\n",
		"build.sh":         "#!/bin/bash\n# go test runs elsewhere\necho 'go test ./...' && go build ./...\nse test\n",
		"outer.sh":         "if true; then\n  ./work.sh | tail -5\nfi\n",
		"loop.sh":          "bash loop.sh\n",
		"broken.sh":        "echo 'open\n",
		"sub/in.sh":        "source ../work.sh\n",
		"py.sh":            "cat > note.txt <<'EOF'\ngo test ./...\nEOF\nOUT=$(pytest -q)\n",
		"doc.sh":           "cat > note.txt <<'EOF'\ngo test ./...\nEOF\n",
		"work.ps1":         "Set-Location se\r\ngo test ./...\r\n",
		"/tmp/se/far.bash": "timeout 600 go test ./... > out.txt 2>&1 &\n",
		"dev.sh":           "case $1 in\ntest) go test ./... ;;\nbuild) go build ./... ;;\nesac\n",
		"lib.sh":           "run_tests() {\n  go test ./...\n}\nfunction more { go test ./...; }\nbuild() { go build ./...; }\nbuild\n",
		"fn.sh":            "check() { go test ./...; }\ncheck\nfunction done_msg() { echo ok; }\n",
		"fns.sh":           "function run_tests() {\n  go test ./...\n}\nfunction build() {\n  go build ./...\n}\nbuild\n",
		"sub.sh":           "check() { go test ./...; }\nOUT=$(check)\n",
		"subs.sh":          "run_tests() (\n  cd se && go test ./...\n)\nbuild() {\n  go build ./...\n}\nbuild\n",
		"many.sh":          strings.Repeat("ls\n", 600) + "go test ./...\n",
		"calls.sh":         "all() { check; }\ncheck() {\n  case x in y) ;; esac\n  { go test ./...; }\n}\nall\n",
		"doc.ps1":          "<#\nIt doesn't run\n  go test ./...\n#>\nWrite-Host hi\n",
		"odd.ps1":          "<# It doesn't #>\nWrite-Host `\"a\ngo test ./...\n",
		"turns.sh":         "for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16; do\n" + strings.Repeat("  ls $i\n", 140) + "done\ngo test ./...\n",
		"large.sh":         "go test ./...\n" + strings.Repeat("# x\n", 20000),
	} {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	for line, script := range map[string]string{
		"bash work.sh":                     "work.sh",
		"sh -x ./work.sh a b":              "work.sh",
		"timeout 100 bash -e work.sh &":    "work.sh",
		"nohup ./work.sh > out.txt 2>&1 &": "work.sh",
		". work.sh":                        "work.sh",
		"bash outer.sh":                    "work.sh",
		"bash turns.sh":                    "turns.sh",
		"(cd sub && bash in.sh)":           "work.sh",
		"cd sub; bash ../work.sh":          "work.sh",
		"S=work.sh; bash $S":               "work.sh",
		"bash py.sh":                       "py.sh",
		"bash /tmp/se/far.bash":            "/tmp/se/far.bash",
		"pwsh -NoProfile -File work.ps1":   "work.ps1",
		"cat > new.sh <<'EOF'\ncd se\ngo test -count=1 ./...\nEOF\nbash new.sh":   "new.sh",
		"cat <<EOF | tee new.sh\ngo test ./...\nEOF\nchmod +x new.sh && ./new.sh": "new.sh",
		"echo 'go test ./...' > new.sh && sh new.sh":                              "new.sh",
		"printf 'cd se\\ngo test ./...\\n' > new.sh; bash new.sh":                 "new.sh",
		"bash -euo pipefail work.sh":                                              "work.sh",
		"bash fn.sh":                                                              "fn.sh",
		"bash sub.sh":                                                             "sub.sh",
		"echo -e 'cd se\\ngo test ./...' > new.sh; bash new.sh":                   "new.sh",
		"bash -o pipefail work.sh":                                                "work.sh",
		"bash calls.sh":                                                           "calls.sh",
		"echo go test ./... > new.sh; bash new.sh":                                "new.sh",
		"echo 'echo done' >> work.sh; bash work.sh":                               "work.sh",
		"echo ls | tee -a work.sh; bash work.sh":                                  "work.sh",
		"bash build.sh; echo 'go test ./...' > build.sh; bash build.sh":           "build.sh",
		"pwsh -File odd.ps1":                                                      "odd.ps1",
		"cat > new.sh <<-EOF && bash new.sh\n\tgo test ./...\n\tEOF":              "new.sh",
	} {
		a := call(t, x, line)
		if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "tests.direct: ") || !strings.Contains(a.Note.Cause, "(in the script "+script+")") || a.Note.Remedy != "se test" {
			t.Errorf("%s: %+v; want a refusal of tests.direct that names %s", line, a, script)
		}
	}
	for _, line := range []string{
		"bash build.sh", "bash doc.sh", "bash loop.sh", "bash broken.sh", "bash gone.sh", "./gone", "cat work.sh", "git add work.sh", "chmod +x work.sh",
		"cat > new.sh <<'EOF'\necho hello\nEOF\nbash new.sh",
		"cat > new.sh <<'EOF'\ngo test ./...\nEOF",                                // it runs nothing; the line that runs it is judged
		"cat > work.sh <<'EOF'\necho hello\nEOF\nbash work.sh",                    // the new text counts, not that of the file
		"cat > a.txt <<'A'; cat > b.sh <<'B'\ngo test ./...\nA\nls\nB\nbash b.sh", // each file has its own text
		"bash -n work.sh", "sh -xn ./work.sh", "bash -o noexec work.sh", "bash dev.sh build", "bash fns.sh", "bash subs.sh", "bash many.sh", ". lib.sh; build", "bash large.sh", "pwsh -File doc.ps1",
		"git commit -F - <<'EOF'\ngo test ./... passes\nEOF\ncat > n.sh <<'EOF'\necho hi\nEOF\nbash n.sh",
		"cat <<'EOF'\ngo test ./...\nEOF\ncat > n.sh; bash n.sh",
		"echo 'go test ./...' > n.sh; echo ls > n.sh; bash n.sh",
		"sed 's/go test/se test/' > n.sh <<'EOF'\ngo test ./...\nEOF\nbash n.sh",
		"cp build.sh work.sh; bash work.sh",
	} {
		if a := call(t, x, line); a.Kind != cli.Done {
			t.Errorf("%s: %+v; want an ordinary script to run", line, a)
		}
	}
}

// The tool of PowerShell: . runs a .ps1, and a file that the line writes with a text that the guard does not read is not
// judged by its old text.
func TestAScriptOfPowerShell(t *testing.T) {
	x := door(t, nil)
	_ = x.Files.(*files.Fake).Seed("work.ps1", []byte("go test ./...\r\n"))
	for line, want := range map[string]bool{`. .\work.ps1`: false, `& ./work.ps1`: false, `Set-Content work.ps1 'Write-Host hi'; .\work.ps1`: true} {
		args, _ := json.Marshal(map[string]string{"command": line})
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "PowerShell", Cwd: "/w/proj", Chat: "c1", Args: string(args)})
		if (a.Kind == cli.Done) != want {
			t.Errorf("%s: %+v; want it to run: %v", line, a, want)
		}
	}
}

// Nothing before the rest of the line takes a verdict away: with none, the line would pass. The door waits as long as a hook.
func TestNoScriptHidesARule(t *testing.T) {
	chain := "f0() { ls; }\n"
	for i := 1; i < 3000; i++ {
		chain += fmt.Sprintf("f%d() { f%d; }\n", i, i-1)
	}
	sets := ""
	for i := range 4000 {
		sets += fmt.Sprintf("a%d=1\n", i)
	}
	x := door(t, nil)
	for p, text := range map[string]string{
		"self.sh":  strings.Repeat("echo x >> self.sh\nbash self.sh\n", 3),
		"big.sh":   strings.Repeat("# a long line of a comment\n", 2300),
		"chain.sh": chain + "f2999\n",
		"sets.sh":  sets,
		"deep.sh":  strings.Repeat("{ a;", 10000) + strings.Repeat("}", 10000),
		"loops.sh": strings.Repeat("for f in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16; do echo $f; done\n", 900),
	} {
		_ = x.Files.(*files.Fake).Seed(p, []byte(text))
	}
	again := ""
	for i := range 100 {
		again += fmt.Sprintf("echo x%d >> big.sh; bash big.sh; ", i)
	}
	for _, first := range []string{"cat > x.txt <<'EOF'\n" + strings.Repeat("a line of the text of the document\n", 20000) + "EOF\n",
		"bash self.sh; ", again, "bash chain.sh; ", "bash sets.sh; ", "bash deep.sh; ", "bash loops.sh; ", chain, strings.Repeat("case;", 3000) + strings.Repeat("};", 3000), strings.Repeat("{ a;", 3000) + strings.Repeat("esac;", 3000),
		"-/printf; ", "-/echo -n; ", "-/set-content; ", "-/tee; ", "echo; ", "printf > n.sh; ", "{ ; }; } esac; () { "} {
		a := call(t, x, first+"git push --no-verify origin work")
		if a.Kind != cli.Refusal || strings.HasPrefix(a.Note.Cause, "tests.direct") {
			t.Errorf("%.60q: %.300v", first, a)
		}
	}
	args, _ := json.Marshal(map[string]string{"command": "<# a <#>\ngit push --no-verify origin work"})
	if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "PowerShell", Cwd: "/w/proj", Chat: "c1", Args: string(args)}); a.Kind != cli.Refusal {
		t.Errorf("after a comment of PowerShell: %+v", a)
	}
}
