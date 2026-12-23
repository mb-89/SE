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
		"git push origin $BRANCH":                                   "allow",
		"git -C $DIR commit -m x":                                   "allow", // another repository, as far as SE knows
		`git checkout -b "fix-$(date +%s)" && git commit -m x`:      "allow",
		"git checkout $FILE && git commit -m x":                     "refuse", // it may be a path
		"git log --oneline $BASE..HEAD | head -5; git diff $(date)": "allow",
	} {
		if got, a := guardPushDev(t, line, "main", "git.dev-branch", "block"); got != want || strings.Contains(a.Note.Cause, "\x00") {
			t.Errorf("on main, %s: %s, want %s: %+v", line, got, want, a.Note)
		}
	}
}

// A cd that the guard cannot follow, or that fails, frees no command after it: the line is judged by the project that the shell was
// in. What runs only when the cd worked is of the folder that the cd names.
func TestACdThatFailsFreesNothing(t *testing.T) {
	check := func(line, want string) {
		t.Helper()
		if got, a := guardPushDev(t, line, "main", "git.dev-branch", "block", "private.send", "off"); got != want {
			t.Errorf("%s: %s, want %s: %+v", line, got, want, a.Note)
		}
	}
	for i, act := range []string{"git push origin main", "git push origin HEAD:main", "git commit -m x"} {
		for line, want := range map[string]string{
			// the cd fails, and the act runs where the shell was
			"cd /tmp/se/missing; %s":                  "refuse",
			"cd /tmp/se/missing\n%s":                  "refuse",
			"cd /tmp/se/missing || true; %s":          "refuse",
			"cd /tmp/se/missing || echo no; %s":       "refuse",
			"cd /tmp/se/missing && ls; %s":            "refuse",
			"cd /tmp/se/missing 2>/dev/null; %s":      "refuse",
			"pushd /tmp/se/missing; %s":               "refuse",
			"cd gone; %s":                             "refuse",
			"cd /tmp/se/missing; cd gone; %s":         "refuse",
			"cd /tmp/se/missing && cd /other; %s":     "allow", // /other is there: the first cd is the one that may fail
			"cd /tmp/se/missing; sh -c '%s'":          "refuse",
			"cd /tmp/se/missing; (%s)":                "refuse",
			"cd /tmp/se/missing; X=$(%s)":             "refuse",
			"cd /tmp/se/missing; ls && %s":            "refuse",
			"set -e; cd /tmp/se/missing && ls; %s":    "refuse",
			"set -e; set +e; cd /tmp/se/missing; %s":  "refuse",
			"(cd /tmp/se/missing || exit 1); %s":      "refuse",
			"(cd /other; ls); %s":                     "refuse",
			"mkdir /other/a; cd /tmp/se/missing; %s":  "refuse",
			"cd /tmp/se/missing; echo x > a.md; %s":   "refuse",
			"cd /tmp/se/missing; mkdir -p a; %s":      "refuse",
			"cd /tmp/se/missing; cd ../../w/proj; %s": "refuse", // from the project that is /w/w/proj, and nobody is sure
			"test -d x || cd /other && %s":            "refuse",
			// the cd moves another shell, or does not run
			"cd /other & %s":                   "refuse",
			"cd /other && ls & %s":             "refuse",
			"cd /other | cat; %s":              "refuse",
			"true || cd /other; %s":            "refuse",
			"cd . || cd /other; %s":            "refuse",
			"[ -d /other/x ] && cd /other; %s": "refuse",
			// nobody knows where it goes
			"cd $X; %s":               "refuse",
			"cd $X && %s":             "refuse",
			"cd \"$(mktemp -d)\"; %s": "refuse",
			"cd -; %s":                "refuse",
			"popd; %s":                "refuse",
			// the act runs only where the cd leads, or not at all
			"cd /tmp/se/missing && %s":                                                    "allow",
			"cd /tmp/se/missing && ls && %s":                                              "allow",
			"cd /tmp/se/missing || exit 1; %s":                                            "allow",
			"cd /tmp/se/missing || return; %s":                                            "allow",
			"cd /tmp/se/missing && ls || exit 1; %s":                                      "allow",
			"set -e; cd /tmp/se/missing; %s":                                              "allow",
			"set -euo pipefail\ncd /tmp/se/missing\n%s":                                   "allow",
			"cd /other; %s":                                                               "allow",
			"[ -d /other ] && cd /other && %s":                                            "allow",
			"cd /other && ls; %s":                                                         "allow",
			"mkdir -p /tmp/se/missing; cd /tmp/se/missing; %s":                            "allow", // the line makes it
			"mkdir -p /tmp/se/missing/a && cd /tmp/se/missing; %s":                        "allow",
			"git clone https://example.com/x.git /tmp/se/missing; cd /tmp/se/missing; %s": "allow",
			"git worktree add /tmp/se/missing HEAD; cd /tmp/se/missing; %s":               "allow",
			"git init /tmp/se/missing; cd /tmp/se/missing; %s":                            "allow",
		} {
			if i == 0 || strings.HasPrefix(line, "cd /tmp/se/missing") && strings.Count(line, " ") < 4 { // the other acts only after the plain forms
				check(strings.ReplaceAll(line, "%s", act), want)
			}
		}
	}
	check("git -C $X push origin main", "refuse")
	check("cd /other; git -C $X push origin main", "allow")
	check("git -C /tmp/se/missing push origin main", "allow") // git itself ends when the folder is not there
	for line, want := range map[string]string{
		"cd /tmp/se/missing; echo x > se.yaml":             "settings.files",
		"cd /tmp/se/missing; cp a se.yaml":                 "settings.files",
		"cd /tmp/se/missing; rm se.yaml":                   "settings.files",
		"cd /tmp/se/missing && echo x > /other/se.yaml":    "files.outside",
		"cd /other; git push --no-verify":                  "git.no-verify",
		"cd /tmp/se/missing; git push --force origin main": "git.force-push",
	} {
		if a := guardProject(t, line, "main", "{}\n", false); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, want+": ") {
			t.Errorf("%s: %+v; want the rule %s", line, a, want)
		}
	}
}
