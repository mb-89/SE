package line

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/process/guards/shell"
)

// A record of SE that a command writes into a commit by hand is found: in a word, a file, a here-document, a pipe and a
// variable, for each command of Git that writes a message.
func TestRecord(t *testing.T) {
	read := func(p string) ([]byte, error) {
		switch p {
		case "msg.txt":
			return []byte("tidy\n\nSE-Fits: R1 UC1 x\n"), nil
		case "fine.txt":
			return []byte("tidy\n\nThe text says what SE-Fits: means.\n"), nil
		}
		return nil, errors.New("no file")
	}
	for text, want := range map[string]string{
		`git commit --allow-empty -m tidy -m "SE-Fits: R1 UC1 4d"`:           "SE-Fits",
		`git commit --amend -m x -m"SE-Fits: R1 UC1 4d"`:                     "SE-Fits",
		`git commit -am "x` + "\n\n" + `SE-Fits-By: person"`:                 "SE-Fits-By",
		`git commit -m x --message="SE-Step: 5.2"`:                           "SE-Step",
		`git commit -m x --trailer "SE-Blessed=kim"`:                         "SE-Blessed",
		`git commit -m x --trailer=SE-Blessed:kim`:                           "SE-Blessed",
		"git commit -F - <<'EOF'\nx\n\nSE-Blessed: kim\nEOF":                 "SE-Blessed",
		`git commit -F msg.txt`:                                              "SE-Fits",
		`git commit --file=msg.txt`:                                          "SE-Fits",
		`git commit -Fmsg.txt`:                                               "SE-Fits",
		`git commit -t msg.txt`:                                              "SE-Fits",
		`cat msg.txt | git commit -F -`:                                      "SE-Fits",
		`git commit -F - < msg.txt`:                                          "SE-Fits",
		`printf 'x\n\nSE-Fits: R1\n' | git commit -F -`:                      "SE-Fits",
		`M="SE-Fits: R1 UC1"; git commit -m x -m "$M"`:                       "SE-Fits",
		`git -C sub merge --no-ff -m x -m "SE-Blessed: kim" work/12`:         "SE-Blessed",
		`git commit-tree abc -m x -m "SE-Fits: R1"`:                          "SE-Fits",
		`git am msg.txt`:                                                     "SE-Fits",
		`git revert HEAD -m x -m "SE-Fits: R1"`:                              "SE-Fits",
		`git commit -m "SE-Decision: retro-3/decision-02"`:                   "",
		`git commit -m "the trailer SE-Fits: of a look"`:                     "",
		`git commit -F fine.txt`:                                             "",
		`git commit -m "x` + "\n\n" + `Co-Authored-By: X"`:                   "",
		`git log --grep "SE-Fits: R1"`:                                       "",
		`git show HEAD | grep "SE-Fits: "`:                                   "",
		`grep "SE-Fits: " msg.txt && git commit -m x`:                        "",
		`git log --format='%(trailers:key=SE-Fits)' && git commit -m "done"`: "",
	} {
		runs, err := shell.Runs(text, shell.Bash, nil)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		if got := Record(runs, text, read); got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

// A message that the line itself writes before the commit is judged by its text in the line. A text that Git reads as no record,
// the subject or a name that SE never writes, is free.
func TestRecordWrittenInTheLine(t *testing.T) {
	read := func(p string) ([]byte, error) {
		return map[string][]byte{"fits.txt": []byte("x\n\nSE-Fits: R1\n"), "fine.txt": []byte("x\n"), "title.txt": []byte("SE-Fits: count each line once\n\nMore.\n")}[p], nil
	}
	for text, want := range map[string]string{
		`printf 't\n\nSE-Fits: R1\n' > m.txt && git commit -F m.txt`:                     "SE-Fits",
		"cat > m.txt <<'EOF'\nt\n\nSE-Fits: R1\nEOF\ngit commit -F m.txt":                "SE-Fits",
		`echo t > m.txt; echo >> m.txt; echo 'SE-Fits: R1' >> m.txt; git commit -Fm.txt`: "SE-Fits",
		`echo 'SE-Fits: R1' | tee -a m.txt; git commit --file=m.txt`:                     "SE-Fits",
		`git commit -m "$(cat fits.txt)"`:                                                "SE-Fits",
		"git commit -m \"`cat fits.txt`\"":                                               "SE-Fits",
		`git commit -m "$(printf 'x\n\nSE-Blessed: kim')"`:                               "SE-Blessed",
		`(cat fine.txt; echo; echo 'SE-Fits: R1') | git commit -F -`:                     "SE-Fits",
		`echo 'SE-Blessed: kim' | cat fine.txt - | git commit -F -`:                      "SE-Blessed",
		`git commit -m x -m "SE-Step: 5.2 of main"`:                                      "SE-Step",
		`git commit -m "SE-flow: a round ends"`:                                          "",
		`git commit -m x -m "SE-flow: a round ends"`:                                     "",
		`git commit -m "SE-Fits: count each line once"`:                                  "",
		`git commit -m "SE-Fits: count each line once" -m "It counted some twice."`:      "",
		`git commit -F title.txt`:                                                        "",
		"git commit -F - <<'EOF'\nSE-Fits: count each line once\n\nMore.\nEOF":           "",
		`git commit -m "$(date): a round"`:                                               "",
		`grep "SE-Fits: " fine.txt && git commit -F fine.txt`:                            "",
		`git log --grep "SE-Fits: R1" > log.txt; git commit -F fine.txt`:                 "",
	} {
		runs, err := shell.Runs(text, shell.Bash, nil)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		if got := Record(runs, text, read); got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

// Each record that the code of SE writes or reads is one that the guard knows.
func TestTheGuardKnowsEachRecord(t *testing.T) {
	name := regexp.MustCompile(`"(SE-[A-Z][A-Za-z-]+)"`)
	n := 0
	err := filepath.WalkDir("../../..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		for _, m := range name.FindAllStringSubmatch(string(b), -1) {
			if n++; m[1] != byHand && !slices.Contains(records(), m[1]) {
				t.Errorf("%s names the record %s, and the guard does not know it", p, m[1])
			}
		}
		return err
	})
	if err != nil || n < 10 {
		t.Fatalf("%d records, %v", n, err)
	}
}

// The same act is found in PowerShell and cmd, and in a line that a shell gives to another one.
func TestRecordInEachShell(t *testing.T) {
	read := func(p string) ([]byte, error) {
		if p == "msg.txt" {
			return []byte("tidy\r\n\r\nSE-Fits: R1 UC1 x\r\n"), nil
		}
		return nil, errors.New("no file")
	}
	for _, c := range []struct {
		k          shell.Kind
		text, want string
	}{
		{shell.Pwsh, `git commit -m tidy -m "SE-Blessed: kim"`, "SE-Blessed"},
		{shell.Pwsh, "git commit -m \"tidy`n`nSE-Blessed: kim\"", "SE-Blessed"},
		{shell.Pwsh, "git commit -m \"tidy\n\nSE-Blessed: kim\"", "SE-Blessed"},
		{shell.Pwsh, "git commit -m 'tidy\n\nSE-Blessed: kim'", "SE-Blessed"},
		{shell.Pwsh, "git commit -m \"tidy`r`n`r`nSE-Blessed: kim\"", "SE-Blessed"},
		{shell.Pwsh, "git commit -m @\"\ntidy\n\nSE-Blessed: kim\n\"@", "SE-Blessed"},
		{shell.Pwsh, "@'\ntidy\n\nSE-Blessed: kim\n'@ | git commit -F -", "SE-Blessed"},
		{shell.Pwsh, `& "C:\Program Files\Git\cmd\git.exe" commit -m x --trailer "SE-Blessed=kim"`, "SE-Blessed"},
		{shell.Pwsh, `$m = "SE-Fits: R1 UC1"; git commit -m x -m $m`, "SE-Fits"},
		{shell.Pwsh, `Get-Content msg.txt | git commit -F -`, "SE-Fits"},
		{shell.Pwsh, `bash -c 'git commit -m x -m "SE-Fits: R1"'`, "SE-Fits"},
		{shell.Bash, `bash -c 'git commit -m x -m "SE-Fits: R1"'`, "SE-Fits"},
		{shell.Bash, `pwsh -c "git commit -m x -m 'SE-Fits: R1'"`, "SE-Fits"},
		{shell.Bash, "(cd sub && git commit -m x \\\n  -m 'SE-Fits: R1')", "SE-Fits"},
		{shell.Cmd, `git commit -m x -m "SE-Fits: R1"`, "SE-Fits"},
		{shell.Cmd, `type msg.txt | git commit -F -`, "SE-Fits"},
		{shell.Pwsh, `git commit -m "the trailer SE-Fits: of a look"`, ""},
		{shell.Pwsh, `git log --grep "SE-Fits: R1"`, ""},
	} {
		runs, err := shell.Runs(c.text, c.k, nil)
		if err != nil {
			t.Errorf("%s %s: %v", c.k, c.text, err)
			continue
		}
		if got := Record(runs, c.text, read); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.k, c.text, got, c.want)
		}
	}
}
