package line

import (
	"errors"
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
		`git commit --allow-empty -m tidy -m "SE-Fits: R1 UC1 4d"`:              "SE-Fits",
		`git commit --amend -m"SE-Fits: R1 UC1 4d"`:                             "SE-Fits",
		`git commit -am "x` + "\n\n" + `SE-Fits-By: person"`:                    "SE-Fits-By",
		`git commit --message="SE-Step: 5.2"`:                                   "SE-Step",
		`git commit -m x --trailer "SE-Blessed=kim"`:                            "SE-Blessed",
		`git commit -m x --trailer=SE-Blessed:kim`:                              "SE-Blessed",
		"git commit -F - <<'EOF'\nx\n\nSE-Blessed: kim\nEOF":                    "SE-Blessed",
		`git commit -F msg.txt`:                                                 "SE-Fits",
		`git commit --file=msg.txt`:                                             "SE-Fits",
		`git commit -Fmsg.txt`:                                                  "SE-Fits",
		`git commit -t msg.txt`:                                                 "SE-Fits",
		`cat msg.txt | git commit -F -`:                                         "SE-Fits",
		`git commit -F - < msg.txt`:                                             "SE-Fits",
		`printf 'x\n\nSE-Fits: R1\n' | git commit -F -`:                         "SE-Fits",
		`M="SE-Fits: R1 UC1"; git commit -m x -m "$M"`:                          "SE-Fits",
		`git -C sub merge --no-ff -m x -m "SE-Blessed: kim" work/12`:            "SE-Blessed",
		`git commit-tree abc -m "SE-Fits: R1"`:                                  "SE-Fits",
		`git am msg.txt`:                                                        "SE-Fits",
		`git revert HEAD -m "SE-Fits: R1"`:                                      "SE-Fits",
		`git commit -qaF msg.txt`:                                               "SE-Fits",
		`git commit -aFmsg.txt`:                                                 "SE-Fits",
		`cat msg.txt | git commit -aF -`:                                        "SE-Fits",
		`cat msg.txt | git commit -F /dev/fd/0`:                                 "SE-Fits",
		`git commit -F <(cat msg.txt)`:                                          "SE-Fits",
		`git commit -m "$(cat msg.txt)"`:                                        "SE-Fits",
		"git commit -m \"`cat msg.txt`\"":                                       "SE-Fits",
		`M=$(cat msg.txt); git commit -m "$M"`:                                  "SE-Fits",
		`GIT_EDITOR="cp msg.txt" git commit`:                                    "SE-Fits",
		`git -c core.editor="cp msg.txt" commit`:                                "SE-Fits",
		`export EDITOR="cp msg.txt"; git commit --amend`:                        "SE-Fits",
		`printf 'x\n\nSE-Fits: R1\n' > new.txt && git commit -F new.txt`:        "SE-Fits",
		"printf 'SE-Step: 1\nSE-Blessed: kim\n' | git commit -F -":              "SE-Blessed",
		`gh pr create --title x --body "x` + "\n\n" + `SE-Blessed: kim"`:        "SE-Blessed",
		`gh pr create -t x -F msg.txt`:                                          "SE-Fits",
		`gh pr merge 7 --squash --body-file msg.txt`:                            "SE-Fits",
		`gh pr merge 7 --squash --subject x -b "SE-Fits: R1"`:                   "SE-Fits",
		`cat msg.txt | gh pr edit 7 --body-file -`:                              "SE-Fits",
		`gh pr edit 7 --body "$(cat msg.txt)"`:                                  "SE-Fits",
		`gh api -X PUT repos/o/r/pulls/7/merge -f commit_message="SE-Fits: R1"`: "SE-Fits",
		`gh api repos/o/r/pulls -F body=@msg.txt`:                               "SE-Fits",
		`gh api repos/o/r/git/commits --input msg.txt`:                          "SE-Fits",
		`gh issue comment 7 --body "SE-Fits: R1"`:                               "",
		`gh api repos/o/r/issues/7/comments -F body=@msg.txt`:                   "",
		`gh pr create -t x -F fine.txt`:                                         "",
		`gh pr list --search "SE-Fits: R1"`:                                     "",
		`gh pr view 7 | grep "SE-Fits: "`:                                       "",
		`git add msg.txt && git commit -m "$(date)"`:                            "",
		`git commit -m "SE-Decision: retro-3/decision-02"`:                      "",
		`git commit -m "the trailer SE-Fits: of a look"`:                        "",
		`git commit -F fine.txt`:                                                "",
		`git commit -m "x` + "\n\n" + `Co-Authored-By: X"`:                      "",
		`git log --grep "SE-Fits: R1"`:                                          "",
		`git show HEAD | grep "SE-Fits: "`:                                      "",
		`grep "SE-Fits: " msg.txt && git commit -m x`:                           "",
		`git log --format='%(trailers:key=SE-Fits)' && git commit -m "done"`:    "",
	} {
		runs, err := shell.Runs(text, false, nil)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		if got := Record(runs, text, read); got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}
