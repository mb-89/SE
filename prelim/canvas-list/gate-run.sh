#!/bin/bash
# The part of SE in the common run of a gate: a throwaway project of two chapters, up to the text of the gate's issue.
# Use: gate-run.sh <the program se> <the file flow.html> <an empty folder>
set -eu
se=$(realpath "$1"); flow=$(realpath "$2"); mkdir -p "$3"; cd "$3"
export HOME=$PWD/home; mkdir -p home project; cd project
git init -q -b main; git config user.name Kim; git config user.email kim@example.com
mkdir -p process .flow ch1/a ch1/gate-prep ch1/gate ch2/a
cp "$flow" .flow/flow.html
git remote add origin https://github.com/o/r.git
printf 'project: {name: run}\n' > se.yaml
printf '/home/\n.se/\n' > .gitignore
cat > process/steps.cue <<'CUE'
package model
uses: {
	"1.1": #Step & {owns: ["ch1/a/"]}
	"1.2": #Step & {inputs: ["1.1"], owns: ["ch1/gate-prep/"]}
	"gate-1": #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}
	"2.0": #Step & {inputs: ["gate-1"], owns: ["ch2/kickoff/"]}
	"2.1": #Step & {inputs: ["2.0"], owns: ["ch2/a/"]}
	"2.2": #Step & {inputs: ["2.1"], owns: ["ch2/gate-prep/"]}
	"gate-2": #Step & {kind: "gate", inputs: ["2.2"], owns: ["ch2/gate/"], holds: [{in: "ch2/gate/", verdict: true}]}
}
CUE
git add -A; git commit -qm "A project of two chapters"; git checkout -qb work/1
echo "The light is 5 bright." > ch1/a/a.md; "$se" 1.1
echo "The chapter is handed over." > ch1/gate-prep/p.md; "$se" 1.2
printf 'In short: The light says how late it is.\n\n## Listed fixes\n\nFix: name the unit of the light, ch1/a/a.md\n\n## Open points\n\nnone\n' > ch1/gate/r.md
"$se" gate-1
echo "== a step of the next chapter before the bless has to be refused"
mkdir -p ch2/kickoff; echo "The goals." > ch2/kickoff/k.md; "$se" 2.0 && exit 1 || echo "refused, as it should be"
echo "== the text of the issue"; cat .se/issues/gate-1.md
echo "Next: hand the issue in, bless it, merge. Then se gate-1 on the merged main names the issues to make now: the listed fixes first."
