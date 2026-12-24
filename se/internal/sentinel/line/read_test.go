package line

import (
	"cmp"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"

	"se/internal/resolve"
	"se/internal/sentinel/shell"
)

// TestRead checks how the sentinel reads shell lines: refused (rule), the files it writes, or allowed. A command it cannot
// read is allowed.
func TestRead(t *testing.T) {
	env := map[string]string{"HOME": "/home/p"}
	for _, c := range []struct{ line, want string }{
		{"git push --no-verify", "refuse git.no-verify"},
		{"git push origin HEAD --no-verify", "refuse git.no-verify"},
		{"ls && git push --no-verify origin work", "refuse git.no-verify"},
		{"git -c core.hooksPath=/dev/null push origin work", "refuse git.hooks-path"},
		{"git -c 'core.hooksPath=/tmp/x' commit -m x", "refuse git.hooks-path"},
		{"git --config-env=core.hooksPath=X push", "refuse git.hooks-path"},
		{"env FOO=1 timeout 5 git push --no-verify", "refuse git.no-verify"},
		{"G=git; $G push --no-verify", "refuse git.no-verify"},
		{"git push origin work", "allow"},
		{"git log --oneline | head -5 2>&1", "allow"},
		{"ls > /dev/null", "allow"},
		{`echo "a; b" 'c > d'`, "allow"},
		{"git commit -m 'x\ny'", "allow"},
		{"echo x > notes.md", "write notes.md"},
		{"cd /etc && echo x > hosts", "write /etc/hosts"},
		{"cp a b", "write b"},
		{"se cfg set rule.x off", "refuse settings.agent-change"},
		{"env SE_CALLER=person se cfg set rule.x off --project", "refuse settings.agent-change"},
		{"se cfg get '*'", "allow"},
		// Finding 8 of the wave 5 review (C04): a reset changes a setting too.
		{"se cfg reset rule.x.level", "refuse settings.agent-change"},
		{"python tools/gen.py", "allow"},
		{"go build ./...", "allow"},
		{"echo $(date)", "allow"},
		{"echo '$(git push --no-verify)' \\`git push --no-verify\\` \"it's\" $(( git push --no-verify ))", "allow"},
		{"echo \"'$(git push --no-verify)'\"", "refuse git.no-verify"},
		{"echo 'it'\"$(git push --no-verify)\"", "refuse git.no-verify"},
		{"echo \"a\"'b $(git push --no-verify)'", "allow"},
		{"echo \"a\" b`echo \\`git push --no-verify\\``", "refuse git.no-verify"},
		{"echo ${1:-x} $? $'a' > ${X:-y}; echo x > a$/$Y", "allow"},
		{"echo $UNSET", "allow"},
		{"echo $HOME", "allow"},
		{"echo 'open", "allow"},
		{"git frobnicate", "allow"},
		// Finding 7 of the wave 1 review: the forms the sentinel can read.
		{"git push --no-verif origin work", "refuse git.no-verify"},
		{"git push --no-veri", "refuse git.no-verify"},
		{"git push --no-verbose origin work", "allow"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/dev/null git push", "refuse git.hooks-path"},
		{"env GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hookspath GIT_CONFIG_VALUE_0=x git push", "refuse git.hooks-path"},
		{"export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=x; git push", "refuse git.hooks-path"},
		{`GIT_CONFIG_PARAMETERS="'core.hooksPath'='/dev/null'" git push`, "refuse git.hooks-path"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=user.name GIT_CONFIG_VALUE_0=x git push", "allow"},
		{"git config core.hooksPath /dev/null", "refuse git.hooks-path"},
		{"git config --local core.hooksPath /dev/null", "refuse git.hooks-path"},
		{"git config set core.hooksPath x", "refuse git.hooks-path"},
		{"git config core.hooksPath", "allow"},
		{"git config --get core.hooksPath", "allow"},
		{"git config --unset core.hooksPath", "allow"},
		// PS3.3: only a person switches the check of a push on or off.
		{"git config se.pre-push false", "refuse git.hooks-path"},
		{"git config --local se.pre-push true", "refuse git.hooks-path"},
		{"git config set se.pre-push false", "refuse git.hooks-path"},
		{"git config --unset se.pre-push", "refuse git.hooks-path"},
		{"git config --unset-all se.pre-push", "refuse git.hooks-path"},
		{"git config unset se.pre-push", "refuse git.hooks-path"},
		{"git -c se.pre-push=false push origin work", "refuse git.hooks-path"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=se.pre-push GIT_CONFIG_VALUE_0=false git push", "refuse git.hooks-path"},
		{"git config --get se.pre-push", "allow"},
		{"git config se.pre-push", "allow"},
		{"se pre-push --on", "refuse acts.reserved"},
		{`bash -c "cd sub && /usr/local/bin/se pre-push --on"`, "refuse acts.reserved"},
		{"se pre-push", "allow"},
		{"se pre-push origin --refs -", "allow"},
		{"sort -o se.yaml x", "refuse settings.files"},
		{"sort -ose.yaml x", "refuse settings.files"},
		{"sort -ro ./se.yaml x", "refuse settings.files"},
		{"sort --output=se.yaml x", "refuse settings.files"},
		{"sort --out se.yaml x", "refuse settings.files"},
		{"uniq --skip-fields 1 x se.yaml", "refuse settings.files"},
		{"uniq --skip-fields 1 x", "allow"},
		{"uniq x .se/sessions/c1.yaml", "refuse settings.files"},
		{"echo 'a = 1' > .se/sessions/c1.yaml", "refuse settings.files"},
		{"cat x >> se.yaml", "refuse settings.files"},
		// Finding 25 of the wave 3 review: git writes a settings file from its store.
		{"git checkout HEAD~1 -- se.yaml", "refuse settings.files"},
		{"git checkout se.yaml", "refuse settings.files"},
		{"git -C . checkout -b x HEAD -- .se/sessions/c1.yaml", "refuse settings.files"},
		{"git restore --source=HEAD~1 se.yaml", "refuse settings.files"},
		{"git restore -s HEAD~1 -W se.yaml", "refuse settings.files"},
		{"git restore --staged se.yaml", "allow"},
		{"git rm se.yaml", "refuse settings.files"},
		{"git rm --cached se.yaml", "allow"},
		{"git mv se.yaml old.toml", "refuse settings.files"},
		{"git checkout -b work", "allow"},
		// se test --mutate: a refused command inside the shell's own words, and after what the sentinel passes over.
		{"if true; then git push --no-verify; fi", "refuse git.no-verify"},
		{"if git push --no-verify; then ls; fi", "refuse git.no-verify"},
		{"while true; do git push --no-verify; done", "refuse git.no-verify"},
		{"{ git push --no-verify; }", "refuse git.no-verify"},
		{"! git push --no-verify", "refuse git.no-verify"},
		{"(cd sub && git push --no-verify)", "refuse git.no-verify"},
		{"bash -c 'ls'; git push --no-verify", "refuse git.no-verify"},
		{"bash -c 'if true; then git push --no-verify; fi'", "refuse git.no-verify"},
		{"cat <<-END\n\tx\n\tEND\ngit push --no-verify", "refuse git.no-verify"},
		{"cat <<END\n\tEND\nEND\ngit push --no-verify", "refuse git.no-verify"},
		{"cat <<END\ngit push --no-verify\nEND\nls", "allow"},
		{"diff <(sort a) <(sort b); git push --no-verify", "refuse git.no-verify"},
		{"echo $(( (1+2)*3 )); git push --no-verify", "refuse git.no-verify"},
		{"ls 2>&1; git push --no-verify", "refuse git.no-verify"},
		{"ls 2> se.yaml", "refuse settings.files"},
		{"echo 2 > se.yaml", "refuse settings.files"},
		{"env -u HOME git push --no-verify", "refuse git.no-verify"},
		{"cd sub; cd /etc; echo x > hosts", "write /etc/hosts"},
		{"echo x > /home/../etc/hosts", "write /etc/hosts"},
		{"command time -o se.yaml ls", "refuse settings.files"},
		{"git config --file other.cfg core.hooksPath", "allow"},
		{"git checkout main -- notes/a.md", "allow"},
		{"git switch main", "allow"},
		{"sort -o out.txt x", "write out.txt"},
		{"uniq -f 1 x y", "write y"},
		{"sort -t o x", "allow"},
		{"uniq -f 1 x", "allow"},
		// Finding 1 of the wave 2 review: an agent's `se cfg set` in a wrapped form.
		{`sh -c "se cfg set rule.chk-029.level off --project --why x"`, "refuse settings.agent-change"},
		{`bash -lc 'cd sub && se cfg set rule.x off'`, "refuse settings.agent-change"},
		{`bash -o pipefail -c "se cfg set rule.x off"`, "refuse settings.agent-change"},
		{`eval "se cfg set rule.x off"`, "refuse settings.agent-change"},
		{"env -u SE_CHAT se cfg set rule.x off", "refuse settings.agent-change"},
		{"env -i PATH=/bin /usr/local/bin/se cfg set rule.x off", "refuse settings.agent-change"},
		{`env -S "se cfg set rule.x off"`, "refuse settings.agent-change"},
		{"echo off | xargs -n 1 se cfg set rule.x", "refuse settings.agent-change"},
		{"exec se cfg set rule.x off", "refuse settings.agent-change"},
		{"command se cfg set rule.x off", "refuse settings.agent-change"},
		{"sudo -u me se cfg set rule.x off", "refuse settings.agent-change"},
		{"timeout -s KILL 5 se cfg set rule.x off", "refuse settings.agent-change"},
		{"nice -n 5 git push --no-verify", "refuse git.no-verify"},
		{`sh -c "sh -c 'git push --no-verify'"`, "refuse git.no-verify"},
		{`sh -c "ls"`, "allow"},
		{"sh tools/x.sh", "allow"},
		// Finding 8 of the wave 2 review (C04 error 3): the other writes to the settings files.
		{"cp /tmp/x se.yaml", "refuse settings.files"},
		{"cp -f /tmp/x ./se.yaml", "refuse settings.files"},
		{"cp /tmp/se.yaml .", "refuse settings.files"},
		{"cp -t .se/sessions /tmp/c9.yaml", "refuse settings.files"},
		{"cp --target-directory=.se/sessions /tmp/c9.yaml", "refuse settings.files"},
		{"mv x se.yaml", "refuse settings.files"},
		{"mv se.yaml se.yaml.bak", "refuse settings.files"},
		{"mv x .se/sessions", "refuse settings.files"},
		{"ln -sf /tmp/x se.yaml", "refuse settings.files"},
		{"install -m 644 x se.yaml", "refuse settings.files"},
		{"rsync -a x se.yaml", "refuse settings.files"},
		{"tee se.yaml", "refuse settings.files"},
		{"printf x | tee -a .se/sessions/c9.yaml", "refuse settings.files"},
		{"echo x | tee out.txt se.yaml > /dev/null", "refuse settings.files"},
		{"sed -i s/a/b/ se.yaml", "refuse settings.files"},
		{"sed -i.bak -e s/a/b/ se.yaml", "refuse settings.files"},
		{"sed --in-place 's/a/b/' .se/sessions/c1.yaml", "refuse settings.files"},
		{"dd if=/tmp/x of=se.yaml", "refuse settings.files"},
		{"truncate -s 0 se.yaml", "refuse settings.files"},
		{"rm se.yaml", "refuse settings.files"},
		{"rm -f .se/sessions/c1.yaml", "refuse settings.files"},
		{"cd .se/sessions && echo a > c9.yaml", "refuse settings.files"},
		{"cd .se && cp /tmp/x sessions/c9.yaml", "refuse settings.files"},
		{"cd /tmp && cd - && echo a > se.yaml", "refuse settings.files"},
		{"sed s/a/b/ se.yaml", "allow"},
		{"sed -n p se.yaml", "allow"},
		{"tee out.txt", "write out.txt"},
		{"cp se.yaml /tmp/x", "write /tmp/x"},
		// Finding 13 of the wave 3 review (CR-7 G2): every line is read, written files included.
		{"mkdir -p build/x && touch build/x/a", "write build/x build/x/a"},
		{"rm -rf dist", "write dist"},
		{"chmod +x tools/a.sh", "write tools/a.sh"},
		{"echo x > $UNSET", "allow"},
		{"cd && echo x > a", "write /home/p/a"},
		{"cd ~ && echo x > a", "write /home/p/a"},
		{"cd ~nobody && echo x > a", "allow"},
		{"find . -name x -delete", "write ."},
		// Finding 6 of the wave 3 review: what a line reads is no write; here-documents, subshells, groups.
		{"cat < se.yaml", "allow"},
		{"wc -l < .se/sessions/c1.yaml", "allow"},
		{"cat 0< se.yaml", "allow"},
		{"echo x <> se.yaml", "refuse settings.files"},
		{"cat <<< 'a b'", "allow"},
		{"cat <<'X' > notes.md\nline > se.yaml\npython x\nX", "write notes.md"},
		{"cat <<-X\n\tpython evil\n\tX\nls", "allow"},
		{"cat <<X | git push --no-verify\nbody\nX", "refuse git.no-verify"},
		{"cat <<X\nbody\nX\ngit push --no-verify", "refuse git.no-verify"},
		{"diff <(git show HEAD:a) b", "allow"},
		{"(cd sub && ls) && ls", "allow"},
		{"{ echo a; echo b; } > out.txt", "write out.txt"},
		{"if true; then echo a > x; fi", "write x"},
		{"cd .se/sessions && ls", "allow"},
		// Finding 9 of the wave 4 review (C04, C13): the settings are se.yaml in the repository root and
		// .se/sessions/ there, no file of that name elsewhere.
		{"echo x > docs/examples/se.yaml", "write docs/examples/se.yaml"},
		{"echo x > /tmp/other/se.yaml", "write /tmp/other/se.yaml"},
		{"cp a sub/.se/sessions/c1.yaml", "write sub/.se/sessions/c1.yaml"},
		{"cd docs && echo x > ../se.yaml", "refuse settings.files"},
		{"cd docs && echo x > se.yaml", "write docs/se.yaml"},
		// Finding 10 of the wave 4 review (E6: -C, -d, -o, find -delete): the writing programs the sentinel reads.
		{"curl -o se.yaml http://x", "refuse settings.files"},
		{"curl -sSo out.json http://x/a", "write out.json"},
		{"curl --output=out.json http://x/a", "write out.json"},
		{"curl -O http://x/f/a.tgz?v=1", "write a.tgz"},
		{"curl --output-dir /etc -O http://x/a", "write /etc/a"},
		{"curl -D h.txt -c jar.txt http://x", "write h.txt jar.txt"},
		{"curl http://x", "allow"},
		{"curl -H 'X: -o' -o - http://x", "allow"},
		{"wget http://x/f/a.tgz", "write a.tgz"},
		{"wget http://x", "write index.html"},
		{"wget -O se.yaml http://x", "refuse settings.files"},
		{"wget -qO- http://x", "allow"},
		{"wget -P /etc http://x/a", "write /etc/a"},
		{"wget -r http://x/", "write ."}, // finding 3 of the wave 5 review: files it cannot name in the root
		{"wget -q -o log.txt -O - http://x", "write log.txt"},
		{"find . -name se.yaml -delete", "refuse settings.files"},
		{"find . -delete", "refuse git.hooks-path"},
		{"find .se -name '*.yaml' -delete", "refuse settings.files"},
		{"find . -name '*.tmp' -delete", "write ."},
		{"find build /tmp/x -name '*.o' -delete", "write build /tmp/x"},
		{"find . -name x", "allow"},
		{"find . -name x -fprint out.txt", "write out.txt"},
		{"find . -exec rm {} ;", "allow"},
		{"tar xf a.tar", "write ."},
		{"tar -xzf a.tgz -C /etc", "write /etc"},
		{"tar --extract --file=a.tar --directory=out", "write out"},
		{"tar -C out -x -f a.tar", "write out"},
		{"tar czf se.yaml src", "refuse settings.files"},
		{"tar -cf out.tar src", "write out.tar"},
		{"tar tf a.tar", "allow"},
		{"tar -tvf a.tar", "allow"},
		{"tar czf - src | cat > out.tgz", "write out.tgz"},
		{"unzip -o a.zip", "write ."},
		{"tar xf a.tar -C build", "write build"},
		{"unzip a.zip -d /etc", "write /etc"},
		{"unzip -qd out a.zip", "write out"},
		{"unzip -l a.zip", "allow"},
		{"unzip -p a.zip x > y", "write y"},
		{"ln -s /etc/passwd p2", "write p2"},
		// Finding 13 of the wave 4 review (E6: tracks cd): a subshell's cd and variables end with it.
		{"(cd /tmp); echo x > se.yaml", "refuse settings.files"},
		{"(cd /etc) && echo x > a", "write a"},
		{"(cd /etc; echo x > a)", "write /etc/a"},
		{"(cd sub; (cd x); echo y > b); echo z > c", "write sub/b c"},
		{"(H=/etc); echo x > $H/a", "allow"},
		{"H=/etc; (H=/x); echo x > $H/a", "write /etc/a"},
		{"cd /etc; (cd /tmp); echo x > a", "write /etc/a"},
		// Breaks of this package that no test saw: the scripts of sed, the shell words, and rare forms of the programs.
		{`sed -n 'w se.yaml' x`, "refuse settings.files"},
		{`sed -n '1,$w se.yaml' x`, "refuse settings.files"},
		{`sed -n '$ w se.yaml' x`, "refuse settings.files"},
		{`sed -n '/a/I,+3!w se.yaml' x`, "refuse settings.files"},
		{`sed -n '\%a/b%w se.yaml' x`, "refuse settings.files"},
		{`sed -n '/a\/b/w se.yaml' x`, "refuse settings.files"},
		{`sed -n '2~3 w se.yaml' x`, "refuse settings.files"},
		{`sed -n '10,20 ! w se.yaml' x`, "refuse settings.files"},
		{`sed -n 'p;w se.yaml' x`, "refuse settings.files"},
		{`sed -n 'q5;w se.yaml' x`, "refuse settings.files"},
		{`sed -n 'l 60;w se.yaml' x`, "refuse settings.files"},
		{`sed -n 's/a/b/;w se.yaml' x`, "refuse settings.files"},
		{`sed -n 's/a/b/gw se.yaml' x`, "refuse settings.files"},
		{`sed -n 's,a\,b,c,;w se.yaml' x`, "refuse settings.files"},
		{`sed -n 'y/ab/cd/;w se.yaml' x`, "refuse settings.files"},
		{`sed -n 'bend;w se.yaml' x`, "refuse settings.files"},
		{`sed -n '/a/{w se.yaml' x`, "refuse settings.files"},
		{"sed -n -e 'a one\\\ntwo' -e 'w se.yaml' x", "refuse settings.files"},
		{"sed 'a one\\\ntwo\nw se.yaml' x", "refuse settings.files"},
		{"sed '# text\nw se.yaml' x", "refuse settings.files"},
		{"sed 'r in.txt\nw se.yaml' x", "refuse settings.files"},
		{`sed 'a w se.yaml' x`, "allow"},
		{`sed 's/w se.yaml/x/' x`, "allow"},
		{`sed 'y/w/x/' se.yaml`, "allow"},
		{`sed --sandbox 'w se.yaml' x`, "allow"},
		{`sed -n 'w /dev/stdout' x`, "allow"},
		{`sed -i -f s.sed se.yaml`, "refuse settings.files"},
		{`sed -n '/' x`, "allow"},
		{`sed -n '1,' x`, "allow"},
		{`sed -n '\' x`, "allow"},
		{`sed s x`, "allow"},
		{`echo x > se.y\aml`, "refuse settings.files"},
		{`echo x > 'se.yaml'`, "refuse settings.files"},
		{`echo "a \" > b" > se.yaml`, "refuse settings.files"},
		{`cat a\;b; git push --no-verify`, "refuse git.no-verify"},
		{`cat <(sort a); git push --no-verify`, "refuse git.no-verify"},
		{`echo "$(ls | wc -l)" && git push --no-verify`, "refuse git.no-verify"},
		{`echo $(ls (a); git push --no-verify`, "allow"},
		{`cat x>se.yaml`, "refuse settings.files"},
		{`cat x 2>se.yaml`, "refuse settings.files"},
		{`a2>se.yaml`, "refuse settings.files"},
		{`cat <x>se.yaml`, "refuse settings.files"},
		{`ls &>se.yaml`, "refuse settings.files"},
		{`ls >&se.yaml`, "refuse settings.files"},
		{`ls >&2`, "allow"},
		{`ls >|se.yaml`, "refuse settings.files"},
		{`; git push --no-verify`, "refuse git.no-verify"},
		{`git push --no-verify &`, "refuse git.no-verify"},
		{"cat <<A <<B\n1\nA\n2\nB\ngit push --no-verify", "refuse git.no-verify"},
		{`echo x > ${HOME}/a`, "write /home/p/a"},
		{`echo x > ${HOME/a`, "allow"},
		{`echo x > $/a`, "write $/a"},
		{`A=se.yaml; unset A; echo x > se.yaml`, "refuse settings.files"},
		{`A=$(ls); echo x > $A`, "allow"},
		{`A=se.yaml; A=$(ls); echo x > $A`, "allow"},
		{`F=se.yaml; env -u F sh -c 'echo x > $F'`, "allow"},
		{`env - git push --no-verify`, "refuse git.no-verify"},
		{`env -- git push --no-verify`, "refuse git.no-verify"},
		{`bash --norc -c 'git push --no-verify'`, "refuse git.no-verify"},
		{`rsync -a --remove-source-files se.yaml /tmp/x`, "refuse settings.files"},
		{`rsync -a se.yaml /tmp/x`, "write /tmp/x"},
		{`ln -s /tmp/se.yaml`, "refuse settings.files"},
		{`cp`, "allow"},
		{`cp a b se.yaml.d`, "write se.yaml.d"},
		{`find -name se.yaml -delete`, "refuse settings.files"},
		{`find -L . -name se.yaml -delete`, "refuse settings.files"},
		{`find -D tree . -name se.yaml -delete`, "refuse settings.files"},
		{`find . -name x -o -name se.yaml -delete`, "refuse settings.files"},
		{`find . -name`, "allow"},
		{`unzip -t a.zip`, "allow"},
		{`chmod`, "allow"},
		{`curl -o - http://x`, "allow"},
		{`tar xfC a.tar /etc`, "write /etc"},
	} {
		rd := read(c.line, env)
		got := "allow"
		switch hits := met(c.line, env); {
		case len(hits) > 0:
			got = "refuse " + hits[0].Rule
		case len(rd.Targets) > 0:
			got = "write " + strings.Join(rd.Targets, " ")
		}
		if got != c.want {
			t.Errorf("%q: %s, want %s (%+v)", c.line, got, c.want, rd)
		}
	}
}

// TestReplaced checks the test runners of the programs list (C38): each is a hit, the step se test replaces.
func TestReplaced(t *testing.T) {
	for line, n := range map[string]int{"go test ./...": 1, "pytest -q": 1, "npx jest && go test": 2, "go build": 0,
		"go build ./test": 0} {
		if got := len(met(line, nil)); got != n {
			t.Errorf("%q: %d hits, want %d", line, got, n)
		}
	}
}

// entries gives what the sentinel rules of the manifests built into se match and guard, as the sentinel joins them.
var entries = sync.OnceValues(func() (paths, commands []Entry) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		panic(err)
	}
	for _, m := range ms {
		for _, r := range m.Rules {
			for _, p := range r.Match {
				commands = append(commands, Entry{Rule: r.Name, Match: p.Pattern, Cause: p.Cause, Remedy: cmp.Or(p.Remedy, r.Remedy)})
			}
			for _, p := range r.Writes {
				paths = append(paths, Entry{Rule: r.Name, Match: p.Pattern, Cause: p.Cause, Remedy: cmp.Or(p.Remedy, r.Remedy), Edits: p.Edits})
			}
		}
	}
	return paths, commands
})

// met gives the hits of a line: the commands that the rules match, and the guarded paths that it writes.
func met(line string, env map[string]string) []Hit {
	_, commands := entries()
	var out []Hit
	runs, _ := shell.Runs(line, false, env)
	for _, r := range runs {
		for _, c := range commands {
			if e, ok := c.Meets(r.Words, r.Vars); ok {
				out = append(out, Hit{Entry: e, words: r.Words})
			}
		}
	}
	for _, h := range read(line, env).Hits {
		if h.target == "" {
			out = append(out, h)
		}
	}
	return out
}

// read reads a shell line that runs in the repository root (an absolute path is outside it), with the rules built
// into se.
func read(line string, env map[string]string) Reading {
	paths, commands := entries()
	return Read(Line{Text: line}, env, func(t string) (string, bool) {
		c := path.Clean(t)
		return c, !path.IsAbs(c) && c != ".." && !strings.HasPrefix(c, "../")
	}, paths, commands)
}

// `~` after `=` and `:` leads a write to the folder the shell expands it to.
func TestReadHomeInAssignments(t *testing.T) {
	for line, want := range map[string]string{
		"dd if=a of=~/x":         "/home/p/x",
		"X=a:~/b; echo y > $X":   "a:/home/p/b",
		"cp a b=c:~p/d":          "b=c:/home/p/d",
		"touch -- --b=~/d":       "--b=~/d",
		"cp a 'of=~/d'":          "of=~/d",
		"export Y=~/e; touch $Y": "/home/p/e",
	} {
		if rd := read(line, map[string]string{"HOME": "/home/p", "USER": "p"}); !slices.Contains(rd.Targets, want) {
			t.Errorf("%s: %+v, want %s", line, rd, want)
		}
	}
}
