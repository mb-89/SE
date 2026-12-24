package line

import (
	"errors"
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
		`git commit --amend -m"SE-Fits: R1 UC1 4d"`:                          "SE-Fits",
		`git commit -am "x` + "\n\n" + `SE-Fits-By: person"`:                 "SE-Fits-By",
		`git commit --message="SE-Step: 5.2"`:                                "SE-Step",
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
		`git commit-tree abc -m "SE-Fits: R1"`:                               "SE-Fits",
		`git am msg.txt`:                                                     "SE-Fits",
		`git revert HEAD -m "SE-Fits: R1"`:                                   "SE-Fits",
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

// The words of a long message name no file: SE opens only what the commands of the line name.
func TestRecordOpensNoWordOfTheMessage(t *testing.T) {
	text := "cat head.txt - <<'EOF' | git commit -F -\n" + strings.Repeat("a line of the message\n", 400) + "EOF"
	runs, err := shell.Runs(text, shell.Bash, nil)
	if err != nil {
		t.Fatal(err)
	}
	opened := map[string]int{}
	if got := Record(runs, text, func(p string) ([]byte, error) { opened[p]++; return nil, errors.New("no file") }); got != "" || opened["head.txt"] != 1 || len(opened) > 6 {
		t.Errorf("%q, opened %v; want head.txt and the words of the two commands", got, opened)
	}
}
