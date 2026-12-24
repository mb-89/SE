package guard_test

import (
	"strings"
	"testing"

	"se/internal/cli"
)

// A word that the guard cannot read, such as $X or $(date), hides no other word: the command gets the answer that it gets
// with a word in its place. The commands in a substitution are commands of the line. want is the rule that refuses, "" for
// none.
func TestAnUnknownWordHidesNoOther(t *testing.T) {
	x := door(t, nil)
	for _, c := range []struct{ line, want string }{
		{"echo $(git push --no-verify)", "git.no-verify"},
		{`echo "a $(git push --no-verify) b"`, "git.no-verify"},
		{"echo `git push --no-verify`", "git.no-verify"},
		{"echo \"`git push --no-verify`\"", "shell.long-text"},
		{"A=$(git push --no-verify)", "git.no-verify"},
		{"echo x > $(git push --no-verify)", "git.no-verify"},
		{"echo $(echo $(git push --no-verify))", "git.no-verify"},
		{"timeout $T git push --no-verify", "git.no-verify"},
		{"git push --no-verify origin $BRANCH", "git.no-verify"},
		{"N=$(go test ./... | wc -l)", "tests.direct"},
		{"cp $SRC /etc/hosts", "files.outside"},
		{"cp $SRC se.yaml", "settings.files"},
		{`sed -i "s/$A/b/" se.yaml`, "settings.files"},
		{"find $D -name se.yaml -delete; cp $A se.yaml", "settings.files"},
		// what agents write often stays allowed
		{"git commit -m \"$(cat <<'EOF'\nFix the door\n\nIt's \"done\": git push --no-verify > /etc/x is wrong :)\nEOF\n)\"", ""},
		{"git commit -qF - <<'EOF'\nIt's fixed: never git push --no-verify\nEOF", ""},
		{`git add -A && git commit -qm "$MSG $(date +%F)" && git push -u origin "$(git branch --show-current)"`, ""},
		{"for f in $(git ls-files '*.go'); do sed -i \"s/a/b/\" \"$f\"; wc -l < $f >> out.txt; done", ""},
		{"while read -r l; do echo \"$l\" >> out.txt; done < in.txt", ""},
		{"if [ \"$X\" == y ]; then echo == ${X:-z} $? $1 \"a$\"; fi", ""},
		{"echo $((1<<2)) $(( (3 > 2) * 2 ))", ""},
		{"mkdir -p $OUT/logs && cp a.txt $OUT/se.yaml && rm -rf \"$OUT\" && mv $A $B && ln -s $A l && ln -s /etc/x $L", ""},
		{"git -C $DIR commit -m x && git -C \"$DIR\" init $B && git --work-tree=$W status", ""},
		{"find $D -name se.yaml -delete", ""},
		{"echo '$(git push --no-verify)' \"\\$(git push --no-verify)\" \"\\`git push --no-verify\\`\"", ""},
		{"X=$(ls # it's a comment)\n); echo \"$X\"", ""},
	} {
		a := call(t, x, c.line)
		if c.want == "" && (a.Kind != cli.Done || len(a.Warnings) > 0) || c.want != "" && (a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, c.want+": ")) {
			t.Errorf("%s\n%+v; want the rule %q", c.line, a, c.want)
		}
	}
	for line, want := range map[string]string{ // on the default branch, which the project guards
		`git commit -m "$(date)"`:                                   "refuse",
		"git push $REMOTE":                                          "refuse",
		"git push origin $SHA:main":                                 "refuse",
		"git reset --hard $SHA":                                     "refuse",
		"git push origin $BRANCH":                                   "other", // refused: it may be the default branch
		"git push origin work/$BRANCH":                              "allow",
		"git -C $DIR commit -m x":                                   "allow", // another repository, as far as SE knows
		`git checkout -b "fix-$(date +%s)" && git commit -m x`:      "allow",
		"git checkout $FILE && git commit -m x":                     "refuse", // it may be a path
		"git log --oneline $BASE..HEAD | head -5; git diff $(date)": "allow",
	} {
		if got, a := guardPushDev(t, line, "main", true); got != want || strings.Contains(a.Note.Cause, "\x00") {
			t.Errorf("on main, %s: %s, want %s: %+v", line, got, want, a.Note)
		}
	}
}
