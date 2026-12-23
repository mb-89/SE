set -e
T=$(mktemp -d); cd $T; export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@e GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@e
git init -q --bare r.git; git init -q -b main p; cd p; printf 'x\n' > se.yaml; git add -A; git commit -qm a; git remote add origin ../r.git; git push -q origin main; git checkout -q -b w
for i in $(seq 1 200); do echo "create refs/heads/b$i HEAD"; done | git -C ../r.git update-ref --stdin 2>/dev/null || for i in $(seq 1 200); do git -C ../r.git update-ref refs/heads/b$i $(git rev-parse HEAD); done
mkdir ../h; cp $1 ../h/act; for n in post-merge pre-push commit-msg; do ln -s act ../h/$n; done
mkdir ../n; printf '#!/bin/sh\necho x >> '$T'/count\nexit 0\n' > ../n/c; chmod +x ../n/c; for n in post-merge pre-push commit-msg; do ln -s c ../n/$n; done
one() { # name, command
  rm -f $T/count; GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=$T/n sh -c "$2" >/dev/null 2>&1; c=$(cat $T/count 2>/dev/null | wc -l)
  a=$(date +%s%N); for k in 1 2 3 4 5 6 7 8 9 10; do sh -c "$2" >/dev/null 2>&1; done; b=$(date +%s%N)
  for k in 1 2 3 4 5 6 7 8 9 10; do CLAUDECODE=1 GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=$T/h sh -c "$2" >/dev/null 2>&1; done; d=$(date +%s%N)
  echo "$1: $c starts of the script; $(( (b-a)/10000 )) us without, $(( (d-b)/10000 )) us with"
}
one "status" "git status"
one "commit" "git commit --allow-empty -m x"
one "checkout of a branch" "git checkout w; git checkout -"
one "new branch and back" "git checkout -B y; git checkout w"
one "fetch, nothing new" "git fetch origin"
one "fetch, 200 new branches" "git for-each-ref --format='delete %(refname)' refs/remotes/origin/b* | git -c core.hooksPath=/dev/null update-ref --stdin; git fetch origin"
one "push of a branch" "git commit --allow-empty -m x; git push origin w"
one "stash and pop" "echo a >> se.yaml; git stash; git stash pop; git checkout se.yaml"
for i in 1 2 3 4 5 6 7 8 9 10; do echo $i > f$i; git add f$i; git commit -qm $i; done
one "rebase of 10 commits" "git checkout -B z w; git rebase --force-rebase HEAD~10"
rm -rf $T
